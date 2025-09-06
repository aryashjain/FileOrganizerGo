# 📂 File Organizer API (Go)

A simple **file organizer** written in Go.  
It scans a folder, groups files by extension into categories (Images, Docs, Music, Videos, Others), and can either:  
- **Simulate** how the folder would look (`apply=false`)  
- **Actually move files** into category folders (`apply=true`)  

---

## 🔹 Features
- Organize files by extension into categories.  
- Supports both **simulation (dry run)** and **real organization**.  
- Exposes a simple **REST API**:  
  - `POST /organize` → returns before & after folder structure.  
- Modular code:  
  - `organizer` package = business logic.  
  - `api` package = HTTP handlers.  
  - `main.go` = server entry point.  

---
POST /organize
Content-Type: application/json

{
  "path": "C:/Users/YourName/TestFolder",
  "apply": false
}
