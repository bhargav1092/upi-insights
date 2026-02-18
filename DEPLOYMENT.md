# Production Deployment Guide

## 🚀 Deploy UPI Insights Web Server

This guide covers deploying the web upload server to production environments.

---

## 🏗️ Build for Production

### Step 1: Build Binary

```bash
# Build optimized binary
cd upi-insights
go build -o upi-insights -ldflags="-s -w"

# Verify binary
./upi-insights --server
```

**Binary size:** ~15-20MB (with dependencies)

### Step 2: Test Locally

```bash
# Run the binary
./upi-insights --server

# Test in browser
open http://localhost:8080
```

---

## 🐳 Docker Deployment

### Create Dockerfile

```dockerfile
# upi-insights/Dockerfile
FROM golang:1.21-alpine AS builder

# Install dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o upi-insights .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/upi-insights .

# Create directories
RUN mkdir -p uploads reports

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./upi-insights", "--server"]
```

### Create docker-compose.yml

```yaml
version: '3.8'

services:
  upi-insights:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./uploads:/root/uploads
      - ./reports:/root/reports
    environment:
      - PORT=8080
      - MAX_UPLOAD_SIZE=500MB
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080"]
      interval: 30s
      timeout: 10s
      retries: 3
```

### Build and Run

```bash
# Build Docker image
docker build -t upi-insights:latest .

# Run container
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/uploads:/root/uploads \
  -v $(pwd)/reports:/root/reports \
  --name upi-insights \
  upi-insights:latest

# Or use docker-compose
docker-compose up -d

# View logs
docker logs -f upi-insights
```

---

## ☁️ Cloud Deployment

### Railway.app (Easiest)

1. **Install Railway CLI:**
```bash
npm install -g @railway/cli
```

2. **Login:**
```bash
railway login
```

3. **Create project:**
```bash
cd upi-insights
railway init
```

4. **Deploy:**
```bash
railway up
```

5. **Get URL:**
```bash
railway open
```

**Your app is now live!** 🎉

---

### Fly.io

1. **Install flyctl:**
```bash
curl -L https://fly.io/install.sh | sh
```

2. **Login:**
```bash
flyctl auth login
```

3. **Create fly.toml:**
```toml
app = "upi-insights"

[build]
  builder = "paketobuildpacks/builder:base"

[env]
  PORT = "8080"

[[services]]
  internal_port = 8080
  protocol = "tcp"

  [[services.ports]]
    port = 80
    handlers = ["http"]

  [[services.ports]]
    port = 443
    handlers = ["tls", "http"]

[mounts]
  source = "uploads"
  destination = "/uploads"
```

4. **Deploy:**
```bash
flyctl launch
flyctl deploy
```

5. **View logs:**
```bash
flyctl logs
```

---

### Heroku

1. **Install Heroku CLI:**
```bash
curl https://cli-assets.heroku.com/install.sh | sh
```

2. **Login:**
```bash
heroku login
```

3. **Create Procfile:**
```
web: ./upi-insights --server
```

4. **Create app:**
```bash
heroku create upi-insights-app
```

5. **Add buildpack:**
```bash
heroku buildpacks:set heroku/go
```

6. **Deploy:**
```bash
git push heroku main
```

7. **Open app:**
```bash
heroku open
```

---

## 🔒 Security Hardening

### 1. Add HTTPS

**Using Let's Encrypt:**

```bash
# Install certbot
sudo apt-get install certbot

# Get certificate
sudo certbot certonly --standalone -d yourdomain.com

# Certificates stored at:
# /etc/letsencrypt/live/yourdomain.com/fullchain.pem
# /etc/letsencrypt/live/yourdomain.com/privkey.pem
```

**Update server code:**

```go
// In upload_server.go
func StartUploadServer() {
    // ... existing code ...
    
    log.Fatal(http.ListenAndServeTLS(
        ":443",
        "/etc/letsencrypt/live/yourdomain.com/fullchain.pem",
        "/etc/letsencrypt/live/yourdomain.com/privkey.pem",
        nil,
    ))
}
```

### 2. Add Rate Limiting

```go
import "golang.org/x/time/rate"

var limiter = rate.NewLimiter(10, 100) // 10 req/sec, burst 100

func rateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if !limiter.Allow() {
            http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
            return
        }
        next(w, r)
    }
}

http.HandleFunc("/upload", rateLimitMiddleware(handleUpload))
```

### 3. Add Authentication

```go
import "crypto/subtle"

const (
    adminUser = "admin"
    adminPass = "your-secure-password"
)

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        user, pass, ok := r.BasicAuth()
        
        if !ok || 
           subtle.ConstantTimeCompare([]byte(user), []byte(adminUser)) != 1 ||
           subtle.ConstantTimeCompare([]byte(pass), []byte(adminPass)) != 1 {
            w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        next(w, r)
    }
}
```

### 4. File Upload Validation

```go
func validatePDF(file multipart.File) error {
    // Check magic bytes for PDF
    header := make([]byte, 4)
    if _, err := file.Read(header); err != nil {
        return err
    }
    
    if string(header) != "%PDF" {
        return fmt.Errorf("not a valid PDF file")
    }
    
    // Reset file pointer
    file.Seek(0, 0)
    return nil
}
```

---

## 📊 Monitoring & Logging

### Add Logging

```go
import (
    "log"
    "os"
)

func initLogger() {
    // Create log file
    logFile, err := os.OpenFile("server.log", 
        os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
    if err != nil {
        log.Fatal(err)
    }
    
    // Set output to file
    log.SetOutput(logFile)
    log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}

func logRequest(r *http.Request) {
    log.Printf("[%s] %s %s %s", 
        time.Now().Format("2006-01-02 15:04:05"),
        r.Method,
        r.URL.Path,
        r.RemoteAddr,
    )
}
```

### Health Check Endpoint

```go
func handleHealth(w http.ResponseWriter, r *http.Request) {
    status := map[string]interface{}{
        "status": "healthy",
        "timestamp": time.Now().Unix(),
        "uptime": time.Since(startTime).Seconds(),
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(status)
}

http.HandleFunc("/health", handleHealth)
```

### Metrics Endpoint

```go
var (
    uploadsTotal   int64
    uploadsSuccess int64
    uploadsFailed  int64
)

func handleMetrics(w http.ResponseWriter, r *http.Request) {
    metrics := map[string]interface{}{
        "uploads_total":   uploadsTotal,
        "uploads_success": uploadsSuccess,
        "uploads_failed":  uploadsFailed,
        "success_rate":    float64(uploadsSuccess) / float64(uploadsTotal) * 100,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(metrics)
}
```

---

## 🔧 Environment Configuration

### Create .env file

```bash
# .env
PORT=8080
MAX_UPLOAD_SIZE=500
UPLOAD_DIR=./uploads
REPORTS_DIR=./reports
LOG_LEVEL=info
AUTH_ENABLED=true
AUTH_USER=admin
AUTH_PASS=secure-password
RATE_LIMIT=100
```

### Load environment variables

```go
import (
    "os"
    "github.com/joho/godotenv"
)

func init() {
    // Load .env file
    godotenv.Load()
    
    // Get config
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
}
```

---

## 🌍 Reverse Proxy Setup

### Nginx Configuration

```nginx
# /etc/nginx/sites-available/upi-insights
server {
    listen 80;
    server_name yourdomain.com;
    
    # Redirect to HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name yourdomain.com;
    
    # SSL certificates
    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;
    
    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    
    # Max upload size
    client_max_body_size 500M;
    
    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

**Enable site:**
```bash
sudo ln -s /etc/nginx/sites-available/upi-insights /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

---

## 🔄 Auto-Restart & Process Management

### Systemd Service

```ini
# /etc/systemd/system/upi-insights.service
[Unit]
Description=UPI Financial Insights Server
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/upi-insights
ExecStart=/opt/upi-insights/upi-insights --server
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

**Enable and start:**
```bash
sudo systemctl daemon-reload
sudo systemctl enable upi-insights
sudo systemctl start upi-insights
sudo systemctl status upi-insights
```

---

## 📈 Performance Optimization

### 1. Enable Gzip Compression

```go
import "github.com/NYTimes/gziphandler"

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/", handleHome)
    
    // Wrap with gzip
    http.ListenAndServe(":8080", gziphandler.GzipHandler(mux))
}
```

### 2. Add Caching Headers

```go
func handleStatic(w http.ResponseWriter, r *http.Request) {
    // Cache static files for 1 year
    w.Header().Set("Cache-Control", "public, max-age=31536000")
    http.ServeFile(w, r, filepath)
}
```

### 3. Connection Pooling

```go
server := &http.Server{
    Addr:           ":8080",
    MaxHeaderBytes: 1 << 20,
    ReadTimeout:    30 * time.Minute,
    WriteTimeout:   30 * time.Minute,
}
```

---

## 🎯 Checklist for Production

- [ ] Build optimized binary
- [ ] Set up HTTPS/SSL
- [ ] Configure authentication
- [ ] Add rate limiting
- [ ] Set up logging
- [ ] Configure monitoring
- [ ] Set up auto-restart
- [ ] Configure reverse proxy
- [ ] Set up backups
- [ ] Test file upload limits
- [ ] Load testing
- [ ] Security audit
- [ ] Documentation updated
- [ ] Domain configured
- [ ] DNS records set

---

## 📞 Support & Maintenance

### Regular Tasks

**Daily:**
- Check logs for errors
- Monitor disk space
- Review failed uploads

**Weekly:**
- Clean old uploads (>7 days)
- Check server health
- Review metrics

**Monthly:**
- Update dependencies
- Security patches
- Performance review

### Backup Strategy

```bash
# Backup uploads directory
tar -czf uploads-$(date +%Y%m%d).tar.gz uploads/

# Backup reports
tar -czf reports-$(date +%Y%m%d).tar.gz reports/

# Automated backup script
0 2 * * * /opt/upi-insights/backup.sh
```

---

## 🎉 You're Production Ready!

Your UPI Insights server is now:
- ✅ Deployed to cloud/server
- ✅ Secured with HTTPS
- ✅ Protected with authentication
- ✅ Monitored and logged
- ✅ Auto-restarting on failures
- ✅ Performance optimized
- ✅ Production-grade

**Access your live server and start analyzing!** 🚀
