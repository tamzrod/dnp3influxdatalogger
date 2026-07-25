# Recommended Application Improvements

**Investigation**: KDE-INV-002
**Objective**: Document recommended improvements for dnp3influxdatalogger application
**Status**: Complete

---

## Application Context

The **dnp3influxdatalogger** application is a Go application that:
- Connects to DNP3 outstations as a Master
- Reads data points from outstations
- Logs data to InfluxDB time-series database

### Current Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                   dnp3influxdatalogger                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐         │
│  │  Config     │───►│   Master    │───►│  InfluxDB   │         │
│  │  Loader     │    │  (Library)  │    │   Writer    │         │
│  └─────────────┘    └─────────────┘    └─────────────┘         │
│         │                  │                   │                │
│         │                  │                   │                │
│         ▼                  ▼                   ▼                │
│  ┌─────────────────────────────────────────────────────────┐  │
│  │                    Data Mapping                           │  │
│  │   DNP3 Point ──► InfluxDB Measurement                     │  │
│  │   Timestamp    ──► InfluxDB Timestamp                      │  │
│  │   Quality      ──► InfluxDB Tags                           │  │
│  └─────────────────────────────────────────────────────────┘  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Integration Findings

### Current State

Based on repository structure (`internal/dnp3/`, `internal/influxdb/`):

| Component | Status | Notes |
|-----------|--------|-------|
| Config loading | ✅ Defined | `config.example.yaml` |
| DNP3 integration | ⚠️ Stub only | Empty directory |
| InfluxDB integration | ⚠️ Stub only | Empty directory |
| Data mapping | ❌ Missing | No point mapping |
| Polling loop | ❌ Missing | No polling logic |

### Library Dependency

The application depends on tamzrod/dnp3 which is **not functional** for communication.

---

## Recommendations

### P0: Critical

#### 1. Wait for Library Functionality

**Issue**: Library cannot establish DNP3 communication

**Recommendation**: 
- Monitor tamzrod/dnp3 development
- Consider using opendnp3 temporarily
- Or implement direct DNP3 encoding/decoding

**Effort**: N/A (blocking)

#### 2. Implement Complete DNP3 Master

**Issue**: `internal/dnp3/` is empty

**Recommendation**: Either:
1. Wait for tamzrod/dnp3 TCP transport
2. Use opendnp3 via cgo
3. Implement minimal DNP3 client

```go
// Minimal DNP3 client using opendnp3
import "github.com/StackRox/opendnp3"

// Using opendnp3 as temporary solution
func NewMaster(config *Config) (*Master, error) {
    // Configure opendnp3 master
    // Set up callbacks
    // Return wrapper
}
```

**Effort**: 1-2 weeks (with opendnp3)

---

### P1: High Priority

#### 3. Design Point Mapping System

**Issue**: No mapping from DNP3 points to InfluxDB measurements

**Recommendation**:
```go
// Point mapping configuration
type PointMapping struct {
    DNP3Point    PointSpec    `yaml:"dnp3_point"`
    InfluxMeasurement string   `yaml:"influx_measurement"`
    InfluxField  string        `yaml:"influx_field"`
    Tags         map[string]string `yaml:"tags"`
    Deadband     float64       `yaml:"deadband"`
}

// Example config
points:
  - dnp3_point:
      group: 1      # Binary Input
      variation: 0  # With flags
      index: 0
    influx_measurement: "breakers"
    influx_field: "status"
    tags:
      location: "substation-a"
      device: "breaker-1"
```

**Effort**: 3-5 days
**Priority**: HIGH

#### 4. Implement Polling Strategy

**Issue**: No polling loop defined

**Recommendation**:
```go
type PollingStrategy struct {
    IntegrityPollInterval time.Duration  // Class 0 poll
    EventPollInterval    time.Duration  // Class 1/2/3 poll
    OnChangeOnly         bool           // Only on change
}

func (s *PollingStrategy) Execute(master *Master, db *Database) {
    ticker := time.NewTicker(s.IntegrityPollInterval)
    eventTicker := time.NewTicker(s.EventPollInterval)
    
    for {
        select {
        case <-ticker.C:
            s.pollIntegrity(master, db)
        case <-eventTicker.C:
            s.pollEvents(master, db)
        }
    }
}
```

**Effort**: 1 week
**Priority**: HIGH

#### 5. Implement Quality Handling

**Issue**: No quality flag processing

**Recommendation**:
```go
type QualityFlags uint8

const (
    QualityOnline         QualityFlags = 0x00
    QualityRestart        QualityFlags = 0x01
    QualityCommLost       QualityFlags = 0x02
    QualityRemoteForced   QualityFlags = 0x04
    QualityLocalForced    QualityFlags = 0x08
    QualityOverrange      QualityFlags = 0x10
    QualityReferenceErr   QualityFlags = 0x20
    QualityDiscontinuity  QualityFlags = 0x80
)

// Convert to InfluxDB tags
func (q QualityFlags) ToTags() map[string]string {
    tags := make(map[string]string)
    if q&QualityCommLost != 0 {
        tags["comm_status"] = "lost"
    }
    if q&QualityOverrange != 0 {
        tags["status"] = "overrange"
    }
    return tags
}
```

**Effort**: 2-3 days
**Priority**: HIGH

---

### P2: Medium Priority

#### 6. Implement InfluxDB Writer

**Issue**: `internal/influxdb/` is empty

**Recommendation**:
```go
// InfluxDB writer interface
type InfluxWriter interface {
    Write(measurement string, fields map[string]interface{}, tags map[string]string, timestamp time.Time) error
    WriteBatch(points []Point) error
    Close() error
}

// Implementation using influxdb-go
type InfluxClient struct {
    client *influxdb2.Client
    bucket string
    org    string
}

func (c *InfluxClient) Write(measurement string, fields map[string]interface{}, tags map[string]string, timestamp time.Time) error {
    point := influxdb2.NewPoint(
        measurement,
        tags,
        fields,
        timestamp,
    )
    return c.client.WritePoint(point)
}
```

**Effort**: 1 week
**Priority**: MEDIUM

#### 7. Implement Timestamp Handling

**Issue**: No timestamp source defined

**Recommendation**:
```go
type TimestampSource int

const (
    TimestampSourceOutstation TimestampSource = iota  // Use DNP3 timestamp
    TimestampSourceMaster                             // Use local time
    TimestampSourceHybrid                            // Use DNP3, fallback to master
)

// Convert DNP3 time to time.Time
func ConvertDNP3Time(dnp3Time DNP3Time) time.Time {
    epoch := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
    return epoch.Add(time.Duration(dnp3Time.Milliseconds) * time.Millisecond)
}
```

**Effort**: 2-3 days
**Priority**: MEDIUM

#### 8. Implement Connection Recovery

**Issue**: No reconnection logic

**Recommendation**:
```go
type ConnectionManager struct {
    master         *Master
    maxRetries     int
    retryDelay     time.Duration
    onDisconnect   func()
    onReconnect    func()
}

func (m *ConnectionManager) Run(ctx context.Context) {
    for {
        err := m.master.Connect()
        if err == nil {
            m.onReconnect()
            m.master.HandleEvents(ctx)
        }
        
        // Exponential backoff
        for i := 0; i < m.maxRetries; i++ {
            select {
            case <-ctx.Done():
                return
            case <-time.After(m.retryDelay * time.Duration(i+1)):
                if m.master.Connect() == nil {
                    break
                }
            }
        }
    }
}
```

**Effort**: 3-5 days
**Priority**: MEDIUM

---

### P3: Low Priority

#### 9. Add Metrics

**Recommendation**:
```go
type Metrics struct {
    PointsLogged     counter
    ConnectionStatus gauge
    PollLatency      histogram
    ErrorCount       counter
}
```

#### 10. Add Health Checks

**Recommendation**:
```go
// HTTP health endpoint
func (a *App) HealthHandler(w http.ResponseWriter, r *http.Request) {
    status := struct {
        Status      string    `json:"status"`
        Connected   bool      `json:"connected"`
        LastPoll    time.Time `json:"last_poll"`
        PointsLogged int64   `json:"points_logged"`
    }{
        Status:      "healthy",
        Connected:   a.master.IsConnected(),
        LastPoll:    a.lastPoll,
        PointsLogged: atomic.LoadInt64(&a.pointsLogged),
    }
    json.NewEncoder(w).Encode(status)
}
```

---

## Configuration Schema

### Recommended Config Structure

```yaml
# config.yaml
app:
  name: "dnp3influxdatalogger"
  log_level: "info"

dnp3:
  master:
    address: 0xFFFF
    timeout_ms: 5000
    retries: 3
  
  outstations:
    - id: 1024
      name: "RTU-001"
      host: "192.168.1.100"
      port: 20000
      enabled: true

  polling:
    integrity_interval: 60s    # Class 0
    event_interval: 10s         # Class 1/2/3
    on_change_only: false

influxdb:
  url: "http://localhost:8086"
  token: "${INFLUX_TOKEN}"
  org: "myorg"
  bucket: "dnp3"

points:
  # Binary inputs
  - dnp3:
      group: 1
      variation: 1
      index: 0
    influx:
      measurement: "breakers"
      field: "status"
    tags:
      location: "substation-a"
  
  # Analog inputs
  - dnp3:
      group: 30
      variation: 5  # Double precision
      index: 0
    influx:
      measurement: "sensors"
      field: "voltage"
    deadband: 0.5

  # Counters
  - dnp3:
      group: 20
      variation: 1
      index: 0
    influx:
      measurement: "counters"
      field: "energy"
```

---

## Event Mapping

### DNP3 Event → InfluxDB Point

```
┌─────────────────────────────────────────────────────────────────┐
│                    EVENT MAPPING                                  │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  DNP3 Event:                                                     │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │ Group: 2 (Binary Input Event)                             │   │
│  │ Variation: 1 (Binary Event with Time)                      │   │
│  │ Index: 5                                                   │   │
│  │ Value: true                                                 │   │
│  │ Time: 2026-07-25T02:30:00.000Z                            │   │
│  │ Quality: ONLINE (0x00)                                    │   │
│  └───────────────────────────────────────────────────────────┘   │
│                              │                                  │
│                              ▼                                  │
│  InfluxDB Point:                                                 │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │ Measurement: "breakers"                                    │   │
│  │ Tags:                                                        │   │
│  │   - index: "5"                                             │   │
│  │   - quality: "online"                                       │   │
│  │ Fields:                                                     │   │
│  │   - status: true (as 1)                                    │   │
│  │ Timestamp: 2026-07-25T02:30:00.000Z                       │   │
│  └───────────────────────────────────────────────────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Quality to Tags Mapping

| DNP3 Quality | InfluxDB Tag | Value |
|--------------|--------------|-------|
| 0x00 ONLINE | quality | online |
| 0x01 RESTART | quality | restart |
| 0x02 COMM_LOST | comm_status | lost |
| 0x04 REMOTE_FORCED | forced | remote |
| 0x08 LOCAL_FORCED | forced | local |
| 0x10 OVERRANGE | status | overrange |
| 0x20 REFERENCE_ERR | status | reference_error |
| 0x80 DISCONTINUITY | discontinuity | true |

---

## Summary

| Priority | Item | Effort | Status |
|----------|------|--------|--------|
| P0 | Library TCP Transport | N/A | Blocking |
| P0 | DNP3 Master Integration | 1-2 weeks | Not started |
| P1 | Point Mapping | 3-5 days | Not started |
| P1 | Polling Strategy | 1 week | Not started |
| P1 | Quality Handling | 2-3 days | Not started |
| P2 | InfluxDB Writer | 1 week | Not started |
| P2 | Timestamp Handling | 2-3 days | Not started |
| P2 | Connection Recovery | 3-5 days | Not started |

**Total estimated effort**: 4-6 weeks (after library is ready)

---

## Conclusion

The application cannot progress until the tamzrod/dnp3 library provides working TCP transport. In the meantime:

1. **Document the integration points** - Define interfaces clearly
2. **Design the configuration schema** - Point mapping, polling strategy
3. **Consider temporary solutions** - opendnp3 wrapper
4. **Wait for library maturity** - Monitor tamzrod/dnp3 development

---

*Document created: 2026-07-25*
*Recommendation source: Investigation findings*
