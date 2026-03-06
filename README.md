# Easy Login

โปรเจ็คนี้เป็นระบบล็อกอินผู้ใช้งาน **Go (Golang)** สำหรับ Backend และ **Vue.js** สำหรับ Frontend

## เทคโนโลยีที่ใช้ (Tech Stack)

### Backend
- **Language:** Go (Golang)
- **Framework:** Gin Web Framework
- **Database:** MongoDB (เก็บข้อมูลหลัก)

### Frontend
- **Framework:** Vue.js 3
- **CSS Framework:** Vuetify 4
- **Build Tool:** Vite
- **State Management:** Pinia
- **Router:** Vue Router
- **HTTP Client:** Axios

### Infrastructure
- **Docker & Docker Compose:** สำหรับการจำลองสภาพแวดล้อมและรันระบบทั้งหมด

---

## ความต้องการของระบบ (Prerequisites)

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (จำเป็นต้องติดตั้งก่อนเริ่มใช้งาน)

---

## ขั้นตอนการติดตั้งและรันโปรเจ็ค (Installation & Setup)

1. **Clone Project**
   ```bash
   git clone <repository_url>
   cd Easylogin
   ```

2. **Run with Docker Compose**
   คำสั่งเดียวเพื่อรันทุก Service (Frontend, Backend, Database)
   ```bash
   docker-compose up --build
   ```

   สำหรับ dev
   ```bash
   docker compose -f docker-compose.dev.yml up --build
   ```
   <!-- *หมายเหตุ: ในการรันครั้งแรกอาจใช้เวลาสักครู่เนื่องจากต้อง Build Docker Image * -->

3. **Access the Application**
   - **Frontend:** [http://localhost:8080](http://localhost:8080)
   - **Backend API:** [http://localhost:3000](http://localhost:3000)

---

## โครงสร้างโปรเจ็ค (Project Structure)

```
EasyLogin/
├── backend/                # Source code ส่วน Backend (Go)
│   ├── config/             # การตั้งค่าระบบ
│   ├── controller/         # HTTP (Controller)
│   ├── middleware/         # Gin Middleware (Auth, CORS, etc.)
│   ├── models/             # Database Models
│   ├── router/             # API Routes
│   ├── service/            # Business Logic
├── frontend/               # Source code ส่วน Frontend (Vue.js)
│   ├── src/                
│   ├── Dockerfile          
│   └── vite.config.js      
├── docker-compose.yml      # Configuration สำหรับรันระบบทั้งหมด
└── README.md              # คู่มือการใช้งาน (ไฟล์นี้)
```

<!-- ##  Environment Variables
ระบบมีการตั้งค่า Environment Variables เบื้องต้นไว้ใน `docker-compose.yml` แล้ว แต่หากต้องการแก้ไข สามารถดูได้ที่ไฟล์ `.env` หรือใน `docker-compose.yml` ส่วน `environment` ของ backend service -->

---

## Booking Flow (ขั้นตอนการทำงานของระบบจอง)

1.กดปุ่มสมัครสมาชิกเพื่อแสดงหน้าสมัครสมาชิก
2.กรอกข้อมูล User Password และ Confirm Password โดย Password และ Confirm Password จะต้องเหมือนกันและแสดงข้อมูลการกรอก
  Password เป็น * และทำการกด สมัครสมาชิก เพื่อทำการเพิ่มข้อมูลลงใน ฐานข้อมูล และกลับมายังหน้าเข้าสู่ระบบ 
3.ข้อมูล Password ที่เก็บลงในฐานข้อมูลจะต้องเป็นข้อมูลการเข้ารหัส 
4.กรอกข้อมูล User Password และกดปุ่ม ลงชื่อเข้าใช้งาน เพื่อแสดงยังหน้าหลัก และแสดงชื่อผู้ใช้งาน และมีการ validate Token เป็นแบบ JWT 

---

