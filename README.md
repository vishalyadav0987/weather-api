# 🌦️ Weather API (Golang + Redis)

🔗 **Project Idea:**
https://roadmap.sh/projects/weather-api-wrapper-service

---

A scalable and efficient **REST API** built in **Go (Golang)** that fetches real-time weather data from a 3rd-party API and optimizes performance using **Redis caching**.

---

## 🚀 Features

* 🌍 Fetch real-time weather by city
* ⚡ Redis caching for faster responses
* 🔁 Automatic cache expiration (TTL)
* 📡 External API integration (Visual Crossing)
* 🧾 Clean JSON API responses
* ❌ Graceful error handling (invalid city, API failure, etc.)
* 🧠 Clean Architecture (Domain + Application + Infrastructure)
* 🔌 Dependency Injection (manual)

---

## 📁 Project Structure

```
weather-api
├─ README.md
├─ cmd
│  └─ weather-api
│     └─ main.go
├─ go.mod
├─ go.sum
├─ interfaces
│  └─ http
│     ├─ handler.go
│     └─ router.go
└─ internal
   ├─ application
   │  └─ weather
   │     └─ service.go
   ├─ config
   │  └─ config.go
   ├─ domain
   │  └─ weather
   │     ├─ entity.go
   │     ├─ errors.go
   │     └─ repository.go
   └─ infrastructure
      ├─ provider
      │  └─ weather_api.go
      ├─ redis
      │  └─ redis_repository.go
```

---

## ⚙️ Installation

### 1. Clone Repository

```bash
git clone https://github.com/vishalyadav0987/weather-api.git
cd weather-api
```

---

### 2. Install Dependencies

```bash
go mod tidy
```

---

### 3. Setup Environment Variables

Create a `.env` file in root:

```env
APP_PORT=8069
REDIS_URL=127.0.0.1:6379
WEATHER_API_KEY=your_api_key_here
```

---

### 4. Start Redis

#### Mac (Homebrew)

```bash
brew services start redis
```

#### Stop Redis

```bash
brew services stop redis
```

---

### 5. Run Application

```bash
go run cmd/weather-api/main.go
```

---

## 🧪 Usage

### ▶️ Get Weather by City

```bash
GET /api/v1/weather?city=delhi
```

---

### 📌 Example

```bash
curl "http://localhost:8069/api/v1/weather?city=mumbai"
```

---

## 🖥️ Example Response

```json
{
  "city": "mumbai",
  "temperature_min": 28.3,
  "temperature_max": 34.5,
  "description": "Partially cloudy",
  "humidity": 65.2
}
```

---

## ⚡ How It Works

```
Client → API → Redis (cache)
                ↓ (miss)
            External Weather API
                ↓
            Store in Redis (TTL)
                ↓
             Response
```

---

## ⚠️ Error Handling

* ❌ Missing city → `"city is required"`
* ❌ Invalid city → `"weather data not found"`
* ❌ API failure → `"failed to fetch data from external API"`
* ❌ Cache miss → fallback to API

---

## 🧠 Tech Stack

* Go (Golang)
* Gin (HTTP framework)
* Redis (Caching)
* Visual Crossing Weather API
* Clean Architecture (DDD inspired)

---

## 🏗️ Architecture Highlights

* 🔹 Layered architecture (Domain / Application / Infrastructure)
* 🔹 Interface-based design (loose coupling)
* 🔹 Dependency Injection (manual)
* 🔹 External API abstraction
* 🔹 Cache-first strategy

---

## 🔥 Future Improvements

* 🚦 Rate limiting (prevent abuse)
* 🔄 Retry + circuit breaker for API
* 📊 Metrics (cache hit/miss ratio)
* 🧪 Unit tests with mocks
* 🐳 Docker setup (Redis + API)
* 📍 Support for multiple units (Celsius/Fahrenheit)
* 🗺️ Support for multiple days forecast

---

## 👨‍💻 Author

**Vishal Yadav**

---

## ⭐ If you like this project

Give it a ⭐ on GitHub! 🚀
