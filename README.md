# Go URL Shortener

A minimalist, high-performance URL shortener service built with Go 1.22+. This project demonstrates how to build a functional backend service using only the Go Standard Library, leveraging the latest features for clean and efficient routing.

## Features
- **Go 1.22 Routing**: Utilizing the enhanced `http.NewServeMux` for clean path-based routing (no external frameworks needed).
- **Modern Randomness**: Implements `math/rand/v2` for efficient and thread-safe short code generation.
- **In-Memory Storage**: Super fast URL lookups using Go maps.
- **Clean Architecture**: Simple and readable code under 100 lines.

## Prerequisites
- **Go 1.22** or higher (required for the new `ServeMux` features and `rand/v2`).

## Getting Started

1. **Clone the repository**
   ```bash
   git clone [https://github.com/username/go-url-shortener.git](https://github.com/username/go-url-shortener.git)
   cd go-url-shortener
   ```

2. **Run the server**
   ```bash
   go run main.go
   ```

3. **Test the API**
   ```bash
   curl -X POST http://localhost:8080/shorten -H "Content-Type: application/json" -d '{"url": "https://example.com"}'
   ```

4. **Redirect to the original URL**
   ```bash
   curl http://localhost:8080/{short_code}
   ```

## 📝 License
This project is open source and available for anyone to use, modify, and distribute.
