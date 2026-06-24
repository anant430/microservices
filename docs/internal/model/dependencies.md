📄 dependencies.go — Unique Third-Party Dependency Model
Purpose:
Defines the UniqueDependency struct, which represents a unique third-party dependency (e.g., external service, domain, or host) detected from network traffic. This is used for deduplication, trend tracking, and dependency scoring in your platform.

🧠 Why dependencies.go is used:
One Entry per Dependency:
Tracks distinct domains or IPs used in your microservice traffic.

Dependency Intelligence:
Stores metadata like frequency, last seen time, common status codes, etc., that help assess the reliability or risk of a third-party service.

Optimized for Indexing & Queries:
Enables queries like “how often was api.twitter.com called?”, “what status codes did X return?” etc.

🏗️ Typical Fields in UniqueDependency:
go
Copy
Edit
type UniqueDependency struct {
    URL            string    `json:"url" bson:"url"`                      // Canonicalized domain or host
    FirstSeen      time.Time `json:"first_seen" bson:"first_seen"`      // When it was first detected
    LastSeen       time.Time `json:"last_seen" bson:"last_seen"`        // Most recent detection
    StatusCodes    []int     `json:"status_codes" bson:"status_codes"`  // Seen status codes
    TotalRequests  int       `json:"total_requests" bson:"total_requests"` // Frequency count
}
🔄 Usage in Project:
✅ Inserted once when a new domain/IP is seen

✅ Updated when the dependency is seen again

✅ Queried for generating dashboards and reliability reports