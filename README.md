# 🇰🇷 Hanbok Elegance Authentication

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3.x-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

✨ Immersive Korean Hanbok-themed 3D authentication system with traditional Dancheong patterns, floating Mugunghwa flowers, flying cranes, silk ribbons, and Taegeuk energy. All effects are powered by pure SVG animation.

## ✨ Features

- 🇰🇷 Traditional Korean Dancheong geometric patterns
- 🌸 Floating Mugunghwa (Rose of Sharon) flowers
- 🕊️ Flying crane birds with wing animations
- 🎀 Silk ribbon wave effects
- ☯ Rotating Taegeuk symbol
- ☁️ Korean traditional clouds
- 🎀 Hanbok bow knot decorations
- 🎴 Fan shape elements
- 🌸 Lotus flowers and bamboo forest
- ⚡ Real-time async field validation
- 🔐 Password strength meter
- 🔮 Glassmorphism UI with backdrop blur
- 🔄 No page reload error handling
- 🔑 Session-based authentication

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go Fiber v2 |
| Database | GORM + Pure Go SQLite |
| Frontend | Alpine.js + Tailwind CSS |
| Animation | SVG Animation |
| Auth | bcrypt + Sessions |

## 🚀 Quick Start

Clone and run:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-hanbok
cd go-fiber-auth-hanbok
```

Install dependencies and start:

```bash
go mod tidy
go run .
```

Open http://localhost:3000

## 🔑 Demo Account

| Email | Password |
|-------|----------|
| demo@hanbok.kr | demo123456 |

## 📁 Project Structure

```text
go-fiber-auth-hanbok/
|-- main.go              # Fiber server & handlers
|-- go.mod               # Go modules
|-- render.yaml          # Render deployment
`-- templates/
    |-- login.html       # Login page
    |-- register.html    # Register page
    `-- dashboard.html   # Dashboard
```

## 🎨 Korean Design Elements

- **Dancheong** - Traditional multicolored paintwork on wooden buildings
- **Mugunghwa** - Rose of Sharon, national flower of Korea
- **Taegeuk** - Yin-yang symbol from Korean flag
- **Hanbok** - Traditional Korean clothing with silk ribbons
- **Crane** - Symbol of longevity and peace
- **Lotus** - Symbol of purity
- **Bamboo** - Symbol of integrity

## 🔌 API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | / | Redirect to login/dashboard |
| GET | /login | Login page |
| GET | /register | Registration page |
| GET | /dashboard | Protected dashboard |
| POST | /api/login | Login handler |
| POST | /api/register | Register handler |
| POST | /api/validate | Field validation |
| POST | /logout | Logout handler |

## ⚙️ Environment

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 3000 | Server port |

---

## 🚢 Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)

