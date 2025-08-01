package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
)

type AstroRequest struct {
	Latitude     string `json:"latitude"`
	Longitude    string `json:"longitude"`
	Year         string `json:"year"`
	Month        string `json:"month"`
	Day          string `json:"day"`
	Hour         string `json:"hour"`
	Min          string `json:"min"`
	Sec          string `json:"sec"`
	TimeZone     string `json:"time_zone"`
	DstHour      string `json:"dst_hour"`
	DstMin       string `json:"dst_min"`
	CustomPrompt string `json:"custom_prompt,omitempty"`
}

type Config struct {
	ServerIP     string
	GatewayPort  string
	JyotishPort  string
	GeminiPort   string
}

func loadConfig() *Config {
	serverIP := os.Getenv("SERVER_IP")
	if serverIP == "" {
		serverIP = "192.168.45.100"
	}

	return &Config{
		ServerIP:     serverIP,
		GatewayPort:  "9595",
		JyotishPort:  "9393",
		GeminiPort:   "9494",
	}
}

func main() {
	config := loadConfig()
	
	http.HandleFunc("/astro", handleAstroRequest(config))
	
	fmt.Printf("API Gateway starting on port %s\n", config.GatewayPort)
	fmt.Printf("Jyotish service: %s:%s\n", config.ServerIP, config.JyotishPort)
	fmt.Printf("Gemini service: %s:%s\n", config.ServerIP, config.GeminiPort)
	
	log.Fatal(http.ListenAndServe(":"+config.GatewayPort, nil))
}

func handleAstroRequest(config *Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// CORS 헤더 설정
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request AstroRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}

		if request.Latitude == "" || request.Longitude == "" || 
		   request.Year == "" || request.Month == "" || request.Day == "" ||
		   request.Hour == "" || request.Min == "" || request.Sec == "" {
			http.Error(w, "Missing required fields", http.StatusBadRequest)
			return
		}

		jyotishResponse, err := callJyotishService(config, request)
		if err != nil {
			http.Error(w, fmt.Sprintf("Jyotish service error: %v", err), http.StatusInternalServerError)
			return
		}

		geminiResponse, err := callGeminiService(config, jyotishResponse, request.CustomPrompt)
		if err != nil {
			http.Error(w, fmt.Sprintf("Gemini service error: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write(geminiResponse)
	}
}

func callJyotishService(config *Config, request AstroRequest) ([]byte, error) {
	// 점성술 계산 서비스는 별도 컨테이너로 실행
	jyotishServiceIP := os.Getenv("JYOTISH_SERVICE_IP")
	if jyotishServiceIP == "" {
		jyotishServiceIP = config.ServerIP
	}
	serviceURL := fmt.Sprintf("http://%s:%s/api/calculate", jyotishServiceIP, config.JyotishPort)
	
	timeZoneEncoded := url.QueryEscape(request.TimeZone)
	params := fmt.Sprintf("latitude=%s&longitude=%s&year=%s&month=%s&day=%s&hour=%s&min=%s&sec=%s&time_zone=%s&dst_hour=%s&dst_min=%s&nesting=0&varga=D1&infolevel=basic",
		request.Latitude, request.Longitude, request.Year, request.Month, request.Day,
		request.Hour, request.Min, request.Sec, timeZoneEncoded, request.DstHour, request.DstMin)
	
	fullURL := fmt.Sprintf("%s?%s", serviceURL, params)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("failed to call jyotish service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jyotish service returned status: %d", resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read jyotish response: %v", err)
	}

	return responseBody, nil
}

func callGeminiService(config *Config, jyotishData []byte, customPrompt string) ([]byte, error) {
	url := fmt.Sprintf("http://%s:%s/interpret", config.ServerIP, config.GeminiPort)
	
	// 커스텀 프롬프트가 있으면 요청에 추가
	var requestBody []byte
	if customPrompt != "" {
		// jyotishData를 JSON으로 파싱
		var jyotishJSON map[string]interface{}
		if err := json.Unmarshal(jyotishData, &jyotishJSON); err != nil {
			return nil, fmt.Errorf("failed to parse jyotish response: %v", err)
		}
		
		// 커스텀 프롬프트 추가
		requestWithPrompt := map[string]interface{}{
			"chart": jyotishJSON,
			"custom_prompt": customPrompt,
		}
		
		var err error
		requestBody, err = json.Marshal(requestWithPrompt)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request with prompt: %v", err)
		}
	} else {
		requestBody = jyotishData
	}
	
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to call gemini service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini service returned status: %d", resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read gemini response: %v", err)
	}

	return responseBody, nil
}