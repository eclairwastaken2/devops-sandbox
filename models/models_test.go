package models

import (
    "encoding/json"
    "testing"
    "time"
)

func TestUserJSONRoundTrip(t *testing.T) {
    now := time.Now().UTC().Truncate(time.Second)
    u := User{
        ID:        1,
        Name:      "Alice",
        Email:     "alice@example.com",
        CreatedAt: now,
    }

    b, err := json.Marshal(u)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }

    var u2 User
    if err := json.Unmarshal(b, &u2); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }

    if u2.ID != u.ID || u2.Name != u.Name || u2.Email != u.Email || !u2.CreatedAt.Equal(u.CreatedAt) {
        t.Fatalf("roundtrip mismatch: got %+v want %+v", u2, u)
    }
}

func TestHealthCheckJSONFields(t *testing.T) {
    h := HealthCheck{Status: "ok", Database: "healthy", Time: time.Now().UTC().Format(time.RFC3339)}
    b, err := json.Marshal(h)
    if err != nil {
        t.Fatalf("marshal failed: %v", err)
    }

    var got map[string]interface{}
    if err := json.Unmarshal(b, &got); err != nil {
        t.Fatalf("unmarshal to map failed: %v", err)
    }

    if _, ok := got["status"]; !ok {
        t.Fatalf("missing status field in JSON")
    }
    if _, ok := got["database"]; !ok {
        t.Fatalf("missing database field in JSON")
    }
    if _, ok := got["time"]; !ok {
        t.Fatalf("missing time field in JSON")
    }
}
