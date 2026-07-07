# 🔎 YouTube Playlist Search

A fullstack application that enables fast search inside YouTube playlists — including **private playlists**.

---

## 🚀 Motivation

YouTube does not provide a native way to search within playlists, especially private ones.

This project solves that limitation by allowing users to:

- 🔐 Securely authenticate with Google (OAuth 2.0)
    
- 📂 Fetch and index playlists
    
- 🔎 Instantly search videos by title and description
    

---

## 🧱 Architecture

This project is built using:

- 🧠 **Clean Architecture**
    
- 🔌 **Hexagonal Architecture (Ports & Adapters)**
    
- 📦 **Monorepo structure**
    

---

## 📦 Monorepo Structure

This project follows a **monorepo approach**, where both frontend and backend live in the same repository but are fully decoupled.

### Benefits:

- Single repository for the entire system
    
- Easier local development and setup
    
- Shared versioning and evolution
    
- Better developer experience for demos and evaluations
    

---

### 📁 Project Structure

```bash
.
├── backend/     # Go API (Clean + Hexagonal Architecture)
├── frontend/    # React App (UI layer)
├── docker-compose.yml
└── README.md
```

---

## 🧭 Architecture Diagram (C4 Model)

### 🌍 Level 1 — System Context

```mermaid
flowchart LR

    User["👤 User"]
    Frontend["🌐 Frontend (React App)"]
    Backend["⚙️ Backend API (Go)"]
    Google["🔐 Google OAuth"]
    YouTube["📺 YouTube API"]

    User --> Frontend
    Frontend --> Backend
    Backend --> Google
    Backend --> YouTube
```

#### Description

- The **User** interacts with the React frontend
    
- The frontend communicates with the backend API
    
- The backend:
    
    - Authenticates via Google OAuth
        
    - Fetches data from YouTube API
        
- Only **read-only access** is used
    

---

### 🏗️ Level 2 — Container Diagram

```mermaid
flowchart TB

    subgraph Browser
        Frontend["🌐 React App\n(Vite + Tailwind)"]
    end

    subgraph Backend["⚙️ Go Backend"]
        HTTP["HTTP Adapter\n(Gin/Fiber)"]
        App["Application Layer\n(Use Cases)"]
        Domain["Domain Layer\n(Business Rules)"]
        Ports["Ports (Interfaces)"]
        YouTubeAdapter["YouTube Adapter"]
        SearchAdapter["Search Adapter\n(In-Memory)"]
    end

    Google["🔐 Google OAuth"]
    YouTube["📺 YouTube API"]

    Frontend --> HTTP
    HTTP --> App
    App --> Domain
    App --> Ports
    Ports --> YouTubeAdapter
    Ports --> SearchAdapter
    YouTubeAdapter --> YouTube
    HTTP --> Google
```

#### Description

- Backend follows **Hexagonal Architecture**
    
- Clear separation between domain and infrastructure
    
- External integrations isolated via adapters
    

---

## 🔐 OAuth 2.0 Flow (Sequence Diagram)

```mermaid
sequenceDiagram

    participant User as 👤 User
    participant Frontend as 🌐 Frontend
    participant Backend as ⚙️ Backend
    participant Google as 🔐 Google OAuth
    participant YouTube as 📺 YouTube API

    User->>Frontend: Click "Login with Google"
    Frontend->>Backend: GET /auth/login
    Backend->>Google: Redirect to OAuth consent screen

    User->>Google: Grant permission
    Google->>Backend: Redirect with authorization code

    Backend->>Google: Exchange code for access token
    Google->>Backend: Return access token

    Backend->>YouTube: Fetch playlists (readonly)
    Backend->>Frontend: Return authenticated session

    User->>Frontend: Search videos
    Frontend->>Backend: GET /search?q=...
    Backend->>Frontend: Return results
```

#### Description

- The backend handles the entire OAuth flow securely
    
- Tokens are never exposed to the frontend
    
- Only **read-only permissions** are requested
    
- The application only accesses playlist metadata
    

---

## ⚙️ Backend

- Go
    
- Gin / Fiber
    
- Clean + Hexagonal Architecture
    

### Layers:

- **Domain** → Core business rules (pure)
    
- **Application** → Use cases
    
- **Ports** → Interfaces
    
- **Adapters** → External integrations
    

---

## 🎨 Frontend

- React + Vite
    
- TailwindCSS
    
- TanStack Query
    

### Features:

- 🔐 Google Login
    
- 📂 Playlist listing
    
- 🎯 Playlist selection
    
- 🔎 Real-time search
    

---

## 🔐 Authentication & Security

This application uses **OAuth 2.0 with Google**, following best security practices.

### 🔒 Key security points:

- Uses official Google OAuth flow
    
- Requests **read-only access** (`youtube.readonly`)
    
- ❌ Does NOT modify, delete, or create any user data
    
- ❌ Does NOT upload or change videos or playlists
    
- ✅ Only reads playlist and video metadata
    
- Tokens are securely handled on the backend
    

👉 **Your account remains safe — this app only reads your data.**

---

## 🔎 Search Capabilities

- Case-insensitive search
    
- Partial matching
    
- Fields:
    
    - Title
        
    - Description
        

---

## 🐳 Running Locally

### 1. Clone the repository

```bash
git clone https://github.com/your-username/yt-playlist-search.git
cd yt-playlist-search
```

---

### 2. Configure environment variables

```env
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=http://localhost:8080/auth/callback
```

---

### 3. Run the application

```bash
docker-compose up --build
```

---

### 4. Access

- Frontend: [http://localhost:5173](http://localhost:5173/)
    
- Backend: [http://localhost:8080](http://localhost:8080/)
    

---

## 🧪 Roadmap

- 🔍 Advanced search ranking
    
- ⚡ Incremental indexing
    
- 🧾 Transcript search
    
- 💾 Persistent storage
    
- 🔎 Search engine integration
    
- ☁️ AWS deployment
    

---

## 📊 Highlights

- Monorepo architecture
    
- Secure OAuth with read-only scope
    
- External API integration
    
- Scalable backend design
    
- Clean separation of concerns
    

---

## 🧠 What This Project Demonstrates

- System design
    
- Clean Architecture
    
- Hexagonal Architecture
    
- Secure authentication
    
- API integration
    
- Real-world engineering practices
    

---

## 🤖 AI-Assisted Development

This project was built using modern AI-assisted software development practices.

| Category | Tool |
| --- | --- |
| IDE/Agent | VSCode with Codex |
| Main Model | GPT-5.3 |
| Strategic Support | ChatGPT (GPT-5.5) |
| Methodology | Iterative Feature Development |

The implementation was guided by a clear architectural direction, a modular monorepo structure, and a focused feature scope. AI assistance was used to accelerate implementation, refactoring, and problem solving. Because this repository does not currently rely on formal functional specifications or dedicated technical documentation artifacts, it is better described as an iterative, architecture-driven workflow rather than Spec-Driven Development (SDD).

---

## 📜 License

MIT