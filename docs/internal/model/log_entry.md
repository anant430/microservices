Here’s the detailed documentation for the `log_entry.go` (or similar) file if you're using a `LogEntry` model — typically used for raw or processed network logs stored in MongoDB.

---

## 📄 `log_entry.go` — **Detailed Log Entry Model**

### **Purpose:**

The `LogEntry` struct represents a **single, detailed record of captured network traffic**, whether it's HTTP or HTTPS (via SNI extraction). It acts as the **primary document** stored in the `traffic_logs` MongoDB collection.

This model is essential for **logging, querying, analyzing**, and even visualizing service dependencies and traffic behavior.

---

### 🧠 Why `log_entry.go` is used:

1. **Captures Full Packet Context:**
   Stores both raw metadata (source, destination, port) and application-level details (method, URL, status code, etc.).

2. **Supports Both HTTP and TLS:**

   * For HTTP, it includes URL, method, headers, status code
   * For HTTPS, it stores SNI (Server Name Indication)

3. **Foundation for Traffic Analysis:**
   Used in the API endpoints for querying traffic, frequency, and reliability of dependencies.

4. **MongoDB Compatible:**
   BSON and JSON tags ensure seamless integration with Mongo queries and REST APIs.

---

### 🏗️ Typical `LogEntry` Struct Fields:

```go
type LogEntry struct {
    SourceIP     string    `json:"source_ip" bson:"source_ip"`
    DestIP       string    `json:"dest_ip" bson:"dest_ip"`
    Protocol     string    `json:"protocol" bson:"protocol"`               // "http" or "https"
    Method       string    `json:"method,omitempty" bson:"method,omitempty"` // GET, POST, etc.
    URL          string    `json:"url,omitempty" bson:"url,omitempty"`        // Parsed host+path (HTTP)
    SNI          string    `json:"sni,omitempty" bson:"sni,omitempty"`        // Server Name Indication (TLS)
    StatusCode   int       `json:"status_code,omitempty" bson:"status_code,omitempty"`
    Timestamp    time.Time `json:"timestamp" bson:"timestamp"`             // Capture time
    RawHeaders   string    `json:"raw_headers,omitempty" bson:"raw_headers,omitempty"` // Optional
}
```

---

### 🔄 Usage in Project:

* ✅ Created by `capture/http_parser.go` or `capture/tls_parser.go`
* ✅ Inserted into `traffic_logs` MongoDB collection
* ✅ Queried using `/query` endpoint to inspect traffic by URL, SNI, method, etc.

---

### 📌 Example Stored Document (in MongoDB):

```json
{
  "source_ip": "192.168.1.10",
  "dest_ip": "104.18.21.204",
  "protocol": "https",
  "sni": "api.openai.com",
  "timestamp": "2025-06-12T12:30:45Z"
}
```

Or for HTTP:

```json
{
  "source_ip": "192.168.1.10",
  "dest_ip": "172.217.163.174",
  "protocol": "http",
  "method": "GET",
  "url": "http://example.com/index.html",
  "status_code": 200,
  "timestamp": "2025-06-12T12:31:10Z"
}
```

---

### 🧰 Tips:

* Make sure `Timestamp` is indexed for time-series queries.
* Use `protocol`, `method`, `url`, or `sni` as query filters.
* Add a `service_name` or `microservice_id` if you want to group traffic by internal services.

---

Let me know if you'd like me to generate or review the actual `log_entry.go` file or generate MongoDB indexing strategies!
