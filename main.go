package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Response struct {
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	Port      int       `json:"port"`
	Timestamp time.Time `json:"timestamp"`
}

// Server boot time for browser auto-reload detection
var serverStartTime = time.Now().UnixNano()

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := fmt.Sprintf(`
	<!DOCTYPE html>
	<html lang="vi">
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<title>Go Web Server (Live Reload)</title>
		<style>
			body {
				font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
				background: linear-gradient(135deg, #0f172a 0%, #1e1b4b 100%);
				color: #f8fafc;
				min-height: 100vh;
				display: flex;
				align-items: center;
				justify-content: center;
				margin: 0;
			}
			.card {
				background: rgba(30, 27, 75, 0.7);
				backdrop-filter: blur(12px);
				border: 1px solid rgba(255, 255, 255, 0.1);
				border-radius: 16px;
				padding: 40px;
				max-width: 520px;
				text-align: center;
				box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.5);
			}
			.badge {
				background: #00add8;
				color: #ffffff;
				font-weight: bold;
				padding: 6px 16px;
				border-radius: 20px;
				font-size: 14px;
				display: inline-block;
				margin-bottom: 20px;
			}
			h1 { font-size: 28px; margin-bottom: 12px; }
			p { color: #cbd5e1; font-size: 16px; line-height: 1.6; }
			.btn {
				display: inline-block;
				margin-top: 20px;
				padding: 12px 24px;
				background: #38bdf8;
				color: #0f172a;
				font-weight: 600;
				border-radius: 8px;
				text-decoration: none;
				transition: transform 0.2s;
			}
			.btn:hover { transform: translateY(-2px); }
			.live-badge {
				margin-top: 15px;
				font-size: 13px;
				color: #4ade80;
			}
		</style>
	</head>
	<body>
		<div class="card">
			<div class="badge">🐹 Golang + Live Reload</div>
			<h1>Ứng dụng Go tự động Reload! ⚡</h1>
			<p>Mỗi khi bạn lưu file (Ctrl+S), Server & Trình duyệt22 tự động F5 cập nhật ngay lập tức!</p>
			<div class="live-badge">🟢 Live Reload đang bật trên cổng 8085</div>
			<a href="/api/hello?name=PhamDucQuy" class="btn">Thử nghiệm API JSON</a>
		</div>

		<!-- Script Tự động F5 Trình duyệt khi Server restart -->
		<script>
			const initialTime = %d;
			setInterval(() => {
				fetch('/api/live-reload-check')
					.then(res => res.json())
					.then(data => {
						if (data.time !== initialTime) {
							console.log('Server restarted, reloading page...');
							window.location.reload();
						}
					})
					.catch(() => {});
			}, 1000);
		</script>
	</body>
	</html>
	`, serverStartTime)

	fmt.Fprint(w, html)
}

func apiHelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Golang Learner"
	}

	res := Response{
		Status:    "success",
		Message:   fmt.Sprintf("Chào mừng %s đến vớdi Golang Live Reload Backend!", name),
		Port:      8085,
		Timestamp: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func apiHealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "UP", "engine": "Go 1.26"})
}

func apiLiveReloadCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int64{"time": serverStartTime})
}

func main() {
	port := ":8085"

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/hello", apiHelloHandler)
	http.HandleFunc("/api/health", apiHealthHandler)
	http.HandleFunc("/api/live-reload-check", apiLiveReloadCheckHandler)

	log.Printf("🚀 Golang Live-Reload Server đang khởi chạy tại http://localhost%s\n", port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("❌ Lỗi khi khởi chạy server: %v\n", err)
	}
}
