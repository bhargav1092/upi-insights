package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	uploadDir     = "./uploads"
	maxUploadSize = 500 * 1024 * 1024 // 500MB max file size
)

// StartUploadServer starts the web server for PDF uploads
func StartUploadServer() {
	// Get port from environment (Railway sets PORT automatically)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create directories
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll("./reports", 0755)

	// Setup routes
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/upload", authMiddleware(handleUpload))
	http.HandleFunc("/debug", authMiddleware(handleDebug))
	http.HandleFunc("/analyze", authMiddleware(handleAnalyze))
	http.HandleFunc("/download/", authMiddleware(handleDownload))
	http.Handle("/reports/", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		http.StripPrefix("/reports/", http.FileServer(http.Dir("./reports"))).ServeHTTP(w, r)
	}))

	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║                                                           ║")
	fmt.Println("║       🚀 UPI Financial Insights Upload Server            ║")
	fmt.Println("║                                                           ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("🌐 Server running at: http://localhost:%s\n", port)
	fmt.Println("📤 Upload your UPI transaction PDF (up to 500MB)")
	fmt.Println("📊 Get instant analysis with interactive dashboard")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop the server")
	fmt.Println()

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// handleHome serves the upload page
func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>UPI Financial Insights - Upload</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        
        .container {
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            padding: 50px;
            max-width: 600px;
            width: 100%;
        }
        
        h1 {
            color: #667eea;
            font-size: 2.5rem;
            margin-bottom: 10px;
            text-align: center;
        }
        
        .subtitle {
            color: #666;
            text-align: center;
            margin-bottom: 40px;
            font-size: 1.1rem;
        }
        
        .upload-area {
            border: 3px dashed #667eea;
            border-radius: 15px;
            padding: 60px 40px;
            text-align: center;
            transition: all 0.3s;
            cursor: pointer;
            background: #f8f9ff;
        }
        
        .upload-area:hover {
            border-color: #764ba2;
            background: #f0f1ff;
        }
        
        .upload-area.dragover {
            border-color: #764ba2;
            background: #e8e9ff;
            transform: scale(1.02);
        }
        
        .upload-icon {
            font-size: 4rem;
            margin-bottom: 20px;
        }
        
        .upload-text {
            font-size: 1.2rem;
            color: #333;
            margin-bottom: 10px;
        }
        
        .upload-subtext {
            color: #666;
            font-size: 0.9rem;
        }
        
        input[type="file"] {
            display: none;
        }
        
        .selected-file {
            margin-top: 30px;
            padding: 20px;
            background: #f0f1ff;
            border-radius: 10px;
            display: none;
        }
        
        .selected-file.show {
            display: block;
        }
        
        .file-info {
            display: flex;
            align-items: center;
            justify-content: space-between;
            margin-bottom: 20px;
        }
        
        .file-name {
            font-weight: 600;
            color: #333;
            flex: 1;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }
        
        .file-size {
            color: #666;
            font-size: 0.9rem;
            margin-left: 10px;
        }
        
        .upload-btn {
            width: 100%;
            padding: 15px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 10px;
            font-size: 1.1rem;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s;
        }
        
        .upload-btn:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 20px rgba(102, 126, 234, 0.4);
        }
        
        .upload-btn:disabled {
            background: #ccc;
            cursor: not-allowed;
            transform: none;
        }
        
        .progress-container {
            margin-top: 20px;
            display: none;
        }
        
        .progress-container.show {
            display: block;
        }
        
        .progress-bar {
            width: 100%;
            height: 8px;
            background: #e0e0e0;
            border-radius: 10px;
            overflow: hidden;
        }
        
        .progress-fill {
            height: 100%;
            background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
            width: 0%;
            transition: width 0.3s;
        }
        
        .progress-text {
            text-align: center;
            margin-top: 10px;
            color: #666;
            font-size: 0.9rem;
        }
        
        .features {
            margin-top: 40px;
            padding-top: 40px;
            border-top: 1px solid #e0e0e0;
        }
        
        .feature {
            display: flex;
            align-items: center;
            margin-bottom: 15px;
            color: #666;
        }
        
        .feature-icon {
            font-size: 1.5rem;
            margin-right: 15px;
        }
        
        .error-message {
            background: #fee;
            color: #c33;
            padding: 15px;
            border-radius: 10px;
            margin-top: 20px;
            display: none;
        }
        
        .error-message.show {
            display: block;
        }
        
        .success-message {
            background: #efe;
            color: #3c3;
            padding: 15px;
            border-radius: 10px;
            margin-top: 20px;
            display: none;
        }
        
        .success-message.show {
            display: block;
        }
        
        .result-links {
            margin-top: 20px;
        }
        
        .result-link {
            display: block;
            padding: 12px;
            background: #f0f1ff;
            color: #667eea;
            text-decoration: none;
            border-radius: 8px;
            margin-bottom: 10px;
            font-weight: 600;
            text-align: center;
            transition: all 0.3s;
        }
        
        .result-link:hover {
            background: #667eea;
            color: white;
            transform: translateX(5px);
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>💰 UPI Financial Insights</h1>
        <p class="subtitle">Upload your transaction PDF for instant analysis</p>
        
        <div class="upload-area" id="uploadArea">
            <div class="upload-icon">📄</div>
            <div class="upload-text">Click to upload or drag & drop</div>
            <div class="upload-subtext">PDF files up to 500MB</div>
        </div>
        
        <input type="file" id="fileInput" accept=".pdf" />
        
        <div class="selected-file" id="selectedFile">
            <div class="file-info">
                <span class="file-name" id="fileName"></span>
                <span class="file-size" id="fileSize"></span>
            </div>
            <button class="upload-btn" id="uploadBtn">
                Analyze Transactions
            </button>
        </div>
        
        <div class="progress-container" id="progressContainer">
            <div class="progress-bar">
                <div class="progress-fill" id="progressFill"></div>
            </div>
            <div class="progress-text" id="progressText">Uploading...</div>
        </div>
        
        <div class="error-message" id="errorMessage"></div>
        <div class="success-message" id="successMessage">
            <div style="margin-bottom: 10px;">✅ Analysis complete!</div>
            <div class="result-links" id="resultLinks"></div>
        </div>
        
        <div class="features">
            <div class="feature">
                <span class="feature-icon">📊</span>
                <span>Automatic transaction categorization</span>
            </div>
            <div class="feature">
                <span class="feature-icon">💰</span>
                <span>Monthly cashflow analysis</span>
            </div>
            <div class="feature">
                <span class="feature-icon">🔄</span>
                <span>Recurring payment detection</span>
            </div>
            <div class="feature">
                <span class="feature-icon">⚠️</span>
                <span>Unusual transaction alerts</span>
            </div>
            <div class="feature">
                <span class="feature-icon">📈</span>
                <span>Interactive HTML dashboard</span>
            </div>
        </div>
    </div>
    
    <script>
        const uploadArea = document.getElementById('uploadArea');
        const fileInput = document.getElementById('fileInput');
        const selectedFile = document.getElementById('selectedFile');
        const fileName = document.getElementById('fileName');
        const fileSize = document.getElementById('fileSize');
        const uploadBtn = document.getElementById('uploadBtn');
        const progressContainer = document.getElementById('progressContainer');
        const progressFill = document.getElementById('progressFill');
        const progressText = document.getElementById('progressText');
        const errorMessage = document.getElementById('errorMessage');
        const successMessage = document.getElementById('successMessage');
        const resultLinks = document.getElementById('resultLinks');
        
        let selectedPdfFile = null;
        
        // Click to upload
        uploadArea.addEventListener('click', () => {
            fileInput.click();
        });
        
        // File selection
        fileInput.addEventListener('change', (e) => {
            handleFile(e.target.files[0]);
        });
        
        // Drag and drop
        uploadArea.addEventListener('dragover', (e) => {
            e.preventDefault();
            uploadArea.classList.add('dragover');
        });
        
        uploadArea.addEventListener('dragleave', () => {
            uploadArea.classList.remove('dragover');
        });
        
        uploadArea.addEventListener('drop', (e) => {
            e.preventDefault();
            uploadArea.classList.remove('dragover');
            handleFile(e.dataTransfer.files[0]);
        });
        
        function handleFile(file) {
            if (!file) return;
            
            if (!file.name.toLowerCase().endsWith('.pdf')) {
                showError('Please select a PDF file');
                return;
            }
            
            if (file.size > 500 * 1024 * 1024) {
                showError('File size exceeds 500MB limit');
                return;
            }
            
            selectedPdfFile = file;
            fileName.textContent = file.name;
            fileSize.textContent = formatFileSize(file.size);
            selectedFile.classList.add('show');
            hideError();
            hideSuccess();
        }
        
        uploadBtn.addEventListener('click', async () => {
            if (!selectedPdfFile) return;
            
            uploadBtn.disabled = true;
            progressContainer.classList.add('show');
            hideError();
            hideSuccess();
            
            const formData = new FormData();
            formData.append('pdf', selectedPdfFile);
            
            try {
                const xhr = new XMLHttpRequest();
                
                xhr.upload.addEventListener('progress', (e) => {
                    if (e.lengthComputable) {
                        const percent = (e.loaded / e.total) * 100;
                        progressFill.style.width = percent + '%';
                        progressText.textContent = 'Uploading ' + percent.toFixed(0) + '%';
                    }
                });
                
                xhr.addEventListener('load', async () => {
                    if (xhr.status === 200) {
                        progressText.textContent = 'Analyzing transactions...';
                        
                        const response = JSON.parse(xhr.responseText);
                        
                        if (response.success) {
                            showSuccess(response.files);
                        } else {
                            showError(response.error || 'Analysis failed');
                        }
                    } else {
                        showError('Upload failed: ' + xhr.statusText);
                    }
                    
                    uploadBtn.disabled = false;
                    progressContainer.classList.remove('show');
                    progressFill.style.width = '0%';
                });
                
                xhr.addEventListener('error', () => {
                    showError('Network error occurred');
                    uploadBtn.disabled = false;
                    progressContainer.classList.remove('show');
                });
                
                xhr.open('POST', '/upload');
                xhr.send(formData);
                
            } catch (error) {
                showError('Error: ' + error.message);
                uploadBtn.disabled = false;
                progressContainer.classList.remove('show');
            }
        });
        
        function formatFileSize(bytes) {
            if (bytes >= 1073741824) {
                return (bytes / 1073741824).toFixed(2) + ' GB';
            } else if (bytes >= 1048576) {
                return (bytes / 1048576).toFixed(2) + ' MB';
            } else if (bytes >= 1024) {
                return (bytes / 1024).toFixed(2) + ' KB';
            }
            return bytes + ' bytes';
        }
        
        function showError(message) {
            errorMessage.textContent = message;
            errorMessage.classList.add('show');
        }
        
        function hideError() {
            errorMessage.classList.remove('show');
        }
        
        function showSuccess(files) {
            resultLinks.innerHTML = '';
            
            if (files.dashboard) {
                const dashLink = document.createElement('a');
                dashLink.href = files.dashboard;
                dashLink.className = 'result-link';
                dashLink.textContent = '📊 View Interactive Dashboard';
                dashLink.target = '_blank';
                resultLinks.appendChild(dashLink);
            }
            
            if (files.json) {
                const jsonLink = document.createElement('a');
                jsonLink.href = files.json;
                jsonLink.className = 'result-link';
                jsonLink.textContent = '💾 Download JSON Report';
                jsonLink.download = 'financial_insights.json';
                resultLinks.appendChild(jsonLink);
            }
            
            successMessage.classList.add('show');
        }
        
        function hideSuccess() {
            successMessage.classList.remove('show');
        }
    </script>
</body>
</html>
`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(tmpl))
}

// handleUpload processes the uploaded PDF
func handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form with 500MB max memory
	r.ParseMultipartForm(500 << 20)

	file, header, err := r.FormFile("pdf")
	if err != nil {
		respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "Failed to read file: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Validate file size
	if header.Size > maxUploadSize {
		respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "File size exceeds 500MB limit",
		})
		return
	}

	// Create unique filename
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s", timestamp, filepath.Base(header.Filename))
	filePath := filepath.Join(uploadDir, filename)

	// Save file
	dst, err := os.Create(filePath)
	if err != nil {
		respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "Failed to save file: " + err.Error(),
		})
		return
	}
	defer dst.Close()

	// Copy file with progress tracking
	written, err := io.Copy(dst, file)
	if err != nil {
		respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "Failed to write file: " + err.Error(),
		})
		return
	}

	log.Printf("Uploaded file: %s (%.2f MB)", filename, float64(written)/(1024*1024))

	// Process the PDF
	transactions, err := ExtractTransactionsFromPDF(filePath)
	if err != nil {
		respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "Failed to extract transactions: " + err.Error(),
		})
		return
	}

	if len(transactions) == 0 {
		respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "No transactions found in PDF. Please ensure it contains transaction data.",
		})
		return
	}

	// Analyze transactions
	insights := AnalyzeTransactions(transactions)

	// Create reports directory
	reportsDir := "./reports"
	os.MkdirAll(reportsDir, 0755)

	// Generate reports with unique names
	jsonFile := filepath.Join(reportsDir, fmt.Sprintf("insights_%s.json", timestamp))
	htmlFile := filepath.Join(reportsDir, fmt.Sprintf("dashboard_%s.html", timestamp))

	// Save JSON
	if err := GenerateJSONReport(insights, jsonFile); err != nil {
		log.Printf("Warning: Failed to generate JSON: %v", err)
	}

	// Save HTML
	if err := GenerateHTMLDashboard(insights, htmlFile); err != nil {
		log.Printf("Warning: Failed to generate HTML: %v", err)
	}

	log.Printf("Analysis complete: %d transactions processed", len(transactions))

	// Return success response
	respondJSON(w, map[string]interface{}{
		"success": true,
		"files": map[string]string{
			"dashboard": fmt.Sprintf("/reports/dashboard_%s.html", timestamp),
			"json":      fmt.Sprintf("/reports/insights_%s.json", timestamp),
		},
		"stats": map[string]interface{}{
			"transactions":  len(transactions),
			"totalIncome":   insights.Stats.TotalIncome,
			"totalExpenses": insights.Stats.TotalExpenses,
			"netCashflow":   insights.Stats.NetCashflow,
		},
	})
}

// handleAnalyze serves the analysis results page
func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	// Implementation for displaying analysis results
	// Can be extended based on requirements
	w.Write([]byte("Analysis results page"))
}

// handleDownload serves downloadable files
func handleDownload(w http.ResponseWriter, r *http.Request) {
	// Extract filename from URL
	filename := filepath.Base(r.URL.Path)
	filePath := filepath.Join("./reports", filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}

	// Serve the file
	http.ServeFile(w, r, filePath)
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// handleDebug accepts a PDF upload and returns raw extracted text for diagnosis
func handleDebug(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!DOCTYPE html><html><body>
<h2>Debug: PDF Text Extraction</h2>
<form method="POST" enctype="multipart/form-data">
<input type="file" name="pdf" accept=".pdf"><br><br>
<button type="submit">Extract Raw Text</button>
</form></body></html>`)
		return
	}

	r.ParseMultipartForm(100 << 20)
	file, header, err := r.FormFile("pdf")
	if err != nil {
		http.Error(w, "No file: "+err.Error(), 400)
		return
	}
	defer file.Close()

	// Save temp file
	tmp, err := os.CreateTemp("", "debug_*.pdf")
	if err != nil {
		http.Error(w, "Temp file error: "+err.Error(), 500)
		return
	}
	defer os.Remove(tmp.Name())
	io.Copy(tmp, file)
	tmp.Close()

	// Extract raw text
	data, _ := os.ReadFile(tmp.Name())
	rawText := extractAllText(data)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "=== FILE: %s ===\n", header.Filename)
	fmt.Fprintf(w, "=== EXTRACTED TEXT (%d chars) ===\n\n", len(rawText))
	if len(rawText) > 8000 {
		fmt.Fprint(w, rawText[:8000])
		fmt.Fprintf(w, "\n\n... (truncated, total %d chars)", len(rawText))
	} else {
		fmt.Fprint(w, rawText)
	}
}
