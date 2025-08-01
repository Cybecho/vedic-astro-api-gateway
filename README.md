# Vedic Astrology API Gateway

베다 점성술 통합 서비스를 위한 API Gateway입니다. 사용자의 생년월일 정보를 받아 점성술 계산 서비스와 AI 분석 서비스를 순차적으로 호출하여 통합된 결과를 제공합니다.

## 구조

```
사용자 → API Gateway(9595) → 점성술 계산 서비스(9393) → AI 분석 서비스(9494) → 사용자
```

## API 사용법

### 엔드포인트
- `POST /astro` - 점성술 차트 생성 및 AI 해석

### 요청 형식
```json
{
  "latitude": "37.2635",
  "longitude": "127.0286", 
  "year": "2000",
  "month": "2",
  "day": "7",
  "hour": "6",
  "min": "0",
  "sec": "0",
  "time_zone": "+09:00",
  "dst_hour": "0",
  "dst_min": "0"
}
```

### 사용 예시
```bash
curl -X POST http://localhost:9595/astro \
  -H "Content-Type: application/json" \
  -d '{
    "latitude": "37.2635",
    "longitude": "127.0286",
    "year": "2000",
    "month": "2", 
    "day": "7",
    "hour": "6",
    "min": "0",
    "sec": "0",
    "time_zone": "+09:00",
    "dst_hour": "0",
    "dst_min": "0"
  }'
```

## 로컬 실행

### 직접 실행
```bash
go run main.go
```

### Docker로 실행
```bash
# 빌드
docker build -t vedic-astro-gateway .

# 실행
docker run -p 9595:9595 -e SERVER_IP=192.168.45.100 vedic-astro-gateway
```

### Docker Compose로 실행
```bash
docker-compose up -d
```

## 환경 변수

- `SERVER_IP`: 점성술 계산 서비스와 AI 분석 서비스가 실행 중인 서버 IP (기본값: 192.168.45.100)

## 의존 서비스

1. **점성술 계산 서비스** - `${SERVER_IP}:9393`
2. **AI 분석 서비스** - `${SERVER_IP}:9494`

두 서비스가 모두 실행 중이어야 Gateway가 정상적으로 작동합니다.

## 에러 처리

- 필수 필드 누락: `400 Bad Request`
- 점성술 서비스 오류: `500 Internal Server Error`
- AI 분석 서비스 오류: `500 Internal Server Error`
- JSON 형식 오류: `400 Bad Request`

## 응답 형식

성공 시 AI 분석 서비스에서 반환하는 JSON 형식을 그대로 반환합니다.