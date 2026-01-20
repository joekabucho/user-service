# Go User Service — Clean Architecture REST API

A production-ready **Go (Golang) REST API** showcasing clean architecture principles, idiomatic Go patterns, and scalable backend service design.  
This repository serves as a **reference implementation** for building maintainable, testable, and extensible backend systems in Go.

---

## Overview

This service exposes a simple **User Management REST API** built using modern Go best practices. While intentionally lightweight, the architecture mirrors what is used in real-world, high-scale backend systems.

Key goals:
- Clear separation of concerns
- Framework-agnostic business logic
- Easy extensibility and testability
- Production-oriented design

---

## Architecture

The project follows **Clean Architecture**, ensuring dependencies point inward and business logic remains isolated from infrastructure concerns.

```
cmd/
 └── api/
     └── main.go

internal/
 ├── domain/
 │   └── user.go
 ├── repository/
 │   └── user_repository.go
 ├── service/
 │   └── user_service.go
 └── transport/
     └── http/
         └── user_handler.go
```

---

## Technology Stack

- **Language:** Go (1.21+)
- **HTTP Router:** chi
- **API Style:** REST
- **Architecture:** Clean Architecture

---

## Running the Service

```bash
go mod tidy
go run cmd/api/main.go
```

---

## API Endpoints

### Create User
POST /users

### Get User
GET /users/{id}

---

## Author

Joseph Kabucho  
GitHub: https://github.com/joekabucho  
LinkedIn: https://www.linkedin.com/in/joe-kabucho/

---

## License
MIT License
