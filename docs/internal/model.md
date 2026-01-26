📄 model.go — Shared Model Utilities (Optional/Placeholder)
Purpose:
The model.go file typically serves as a central place for shared interfaces, helper functions, or type aliases that are relevant to all models. If unused now, it can serve as a placeholder for:

Common interfaces (e.g., MongoDocument, ScorableDependency)

Base types reused across multiple models

Centralized validation or transformation functions

🧠 Why model.go is useful:
Modular Scalability:
Keeps core types that might be used across event.go, dependencies.go, etc.

Shared Logic:
Instead of duplicating logic across files, shared code (like time formatting, custom marshaling, etc.) lives here.

✨ Example: Could be added in the future
go
Copy
Edit
type Timestamped struct {
    CreatedAt time.Time `json:"created_at" bson:"created_at"`
    UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}
You can then embed this in TrafficEvent or UniqueDependency to keep timestamps consistent.

