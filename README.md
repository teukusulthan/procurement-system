# Simple Procurement System

This repository contains a simple procurement system developed as part of a technical test for the **Junior Fullstack Engineer** position.

The application allows authenticated users to manage suppliers and items, and to create purchasing transactions where all calculations are handled securely on the backend with proper database consistency.

---

## 📖 Overview

The system consists of a backend API built with **Golang** and a simple frontend built using **HTML**, **jQuery**, and **Tailwind CSS** via CDN.
The backend is responsible for authentication, business logic, and database transactions, while the frontend focuses on user interaction and data submission.

---

## 🛠 Tech Stack

**Backend:**

- Go (Golang)
- Fiber Framework
- GORM ORM
- PostgreSQL
- JWT Authentication

**Frontend:**

- HTML
- jQuery (AJAX and DOM manipulation)
- Tailwind CSS (via CDN)

---

## ✨ Features

**Authentication:**

- User registration and login
- Password hashing using bcrypt
- JWT-based authentication
- Middleware-protected endpoints

**Master Data:**

- Supplier CRUD
- Item CRUD with stock and price management

**Purchasing Transaction:**

- Create purchasing transactions
- **Server-side calculation** of subtotal and grand total
- **Automatic stock update** based on purchase quantity
- **Database transaction (ACID)** to ensure rollback on failure

**Frontend:**

- Login page using AJAX
- Dashboard displaying item inventory
- Purchase page with cart functionality
- Dynamic add and remove items using event delegation
- Submit purchase data in a single JSON payload

---

## 📂 Project Structure

```text
procurement-system/
├── cmd/server/main.go
├── internal/
│   ├── config/
│   ├── database/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── routes/
│   └── services/
├── frontend/
│   ├── login.html
│   ├── dashboard.html
│   └── purchase.html
├── .env
├── go.mod
├── go.sum
└── README.md
```

---

## 🚀 Backend Setup

### 1. Configure Environment Variables

Create a `.env` file in the project root:

```env
DATABASE_DSN=postgres://username:password@localhost:5432/procurement_db?sslmode=disable
JWT_SECRET=your_secret_key
```

> **Note:** Update `username`, `password`, and database name according to your local setup.

### 2. Run the Backend Server

```bash
go run cmd/server/main.go
```

The backend server will run on:
`http://localhost:8080`

**Health check endpoint:**
`GET /health`

---

## 💻 Frontend Usage

The frontend is implemented using static HTML files and does not require a build process.

**Steps to use:**

1. Make sure the backend server is running.
2. Open the following files directly in a browser:
   - `frontend/login.html`
   - `frontend/dashboard.html`
   - `frontend/purchase.html`

---

## 🛒 Purchasing Flow

1. **Login:** User logs in and receives a JWT token.
2. **Token Storage:** The token is stored in the browser and attached to subsequent requests.
3. **Cart:** User selects a supplier and adds items to the cart on the purchase page.
4. **Submit:** Frontend submits purchasing data as a single JSON payload.
5. **Calculation:** Backend calculates subtotal and grand total.
6. **Update:** Backend updates item stock atomically using a database transaction.
7. **Success:** Purchasing transaction is saved successfully.

---

## 📝 Notes

- All price and total calculations are handled on the **backend** for security reasons.
- The frontend does not calculate or trust any pricing values.
- **Database transactions** are used to guarantee data integrity and consistency.

---

Thank you for reviewing this project.
