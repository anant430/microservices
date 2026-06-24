Here's a complete explanation of the contents of your `model.go` file, which defines the data models used to capture and analyze network traffic and service dependencies:

---

### ✅ File: `model.go`

This file defines **three core structs** that represent how data flows through your system:

1. `TrafficLog`
2. `UniqueDependency`
3. `ServiceHealth` (optional, for future health-checking support)

---

### 1. `TrafficLog`

**Purpose:**
Captures **each individual HTTP or HTTPS request** observed by your sniffer tool, whether successful or not.

**Fields:**

* `SourceIP` (`string`):
  The IP address from which the request originated. Typically one of your internal microservices.

* `DestIP` (`string`):
  The IP address the request was sent to — usually a third-party service or internal microservice.

* `URL` (`string`, optional):
  The full HTTP URL if extractable (e.g., from HTTP headers or SNI + path). Omitted if unavailable (like for TLS-only without decryption).

* `Method` (`string`, optional):
  The HTTP method used (GET, POST, PUT, etc.). Also optional since some TLS requests won't expose this.

* `StatusCode` (`int`, optional):
  The HTTP status code returned (200, 404, 503, etc.). If HTTPS is used and not decrypted, this may be missing.

* `Timestamp` (`time.Time`):
  Exact time when the traffic was observed. Important for ordering and time-series analysis.

**Use Cases:**

* Inserted into `traffic_logs` collection in MongoDB.
* Used for timeline visualizations, analytics, debugging.

---

### 2. `UniqueDependency`

**Purpose:**
Aggregates and deduplicates dependency interactions by domain name. One entry per unique third-party domain.

**Fields:**

* `Domain` (`string`):
  The domain of the third-party service (e.g., `api.stripe.com` or `github.com`).

* `FirstSeen` (`time.Time`):
  The timestamp when this domain was first observed in traffic.

* `LastSeen` (`time.Time`):
  The most recent time this domain was accessed.

* `RequestCount` (`int`):
  Total number of times traffic to this domain has been observed.

* `StatusSamples` (`[]int`):
  A slice of recently observed HTTP status codes for this domain. Used for basic health or error trends (e.g., `[200, 200, 503]`).

**Use Cases:**

* Inserted into or updated in `unique_dependencies` collection.
* Useful for dashboards, scoring third-party health, or dependency audits.

---

### 3. `ServiceHealth` *(Optional – for future use)*

**Purpose:**
A potential extension to track **active health metrics** of key services based on observed traffic trends or health checks.

**Fields:**

* `Domain` (`string`):
  Domain of the service being monitored.

* `IsHealthy` (`bool`):
  Indicates whether the service is considered "healthy" based on recent metrics (e.g., <10% errors).

* `CheckedAt` (`time.Time`):
  When the health check or traffic-based evaluation last ran.

* `ErrorRate` (`float64`):
  Percentage of error responses (e.g., 0.12 = 12% error rate).

**Use Cases (future):**

* Trigger alerts or degradation warnings.
* Visualize third-party service stability over time.

---

### 🧠 Design Philosophy:

* `TrafficLog` is **raw** and comprehensive — log every request.
* `UniqueDependency` is **summarized** and updated — gives a per-domain overview.
* `ServiceHealth` is **computed** — for scoring, alerting, and reporting reliability.

Would you like a version of this as a `.md` file or PDF for saving or sharing?
