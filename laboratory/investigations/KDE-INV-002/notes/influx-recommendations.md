# InfluxDB Readiness Recommendations

**Investigation**: KDE-INV-002
**Objective**: Document InfluxDB integration requirements without implementation
**Status**: Complete analysis

---

## Overview

This document provides recommendations for integrating DNP3 data with InfluxDB time-series database. **No implementation is included** - this is a planning document.

---

## Measurement Model

### Option 1: One Measurement Per Point Type

```yaml
measurements:
  - name: "binary_inputs"
    tags:
      - outstation_id
      - point_index
      - location
      - description
    fields:
      - name: "value"
        type: "integer"  # 0 or 1
      - name: "quality"
        type: "string"   # ONLINE, RESTART, etc.
  
  - name: "analog_inputs"
    tags:
      - outstation_id
      - point_index
      - location
      - unit
    fields:
      - name: "value"
        type: "float"
      - name: "quality"
        type: "string"
```

**Pros**: Easy aggregation by type
**Cons**: Many measurements

### Option 2: One Measurement Per Outstation

```yaml
measurements:
  - name: "outstation_1024"
    tags:
      - point_type
      - point_index
    fields:
      - name: "status"      # For binary
      - name: "voltage"    # For analog
      - name: "current"
      - name: "quality"
```

**Pros**: Per-outstation views
**Cons**: Schema per outstation

### Option 3: Unified Measurement (Recommended)

```yaml
measurement: "dnp3_points"
tags:
  - name: "outstation"
    values: ["RTU-001", "RTU-002"]
  - name: "point_type"
    values: ["binary", "analog", "counter"]
  - name: "point_index"
    values: [0, 1, 2, ...]
  - name: "location"
    values: ["substation-a", "substation-b"]
  - name: "quality"
    values: ["online", "restart", "comm_lost"]
fields:
  - name: "value"
    type: "float"  # All values as float
time:
  source: "dnp3"   # or "master", "hybrid"
```

**Pros**: 
- Single measurement for all data
- Easy cross-type queries
- Flexible tag filtering

**Cons**: Need consistent field naming

---

## Timestamp Source

### Options

| Source | Description | Accuracy | Use Case |
|--------|-------------|----------|----------|
| **DNP3 Time** | From outstation | Best (µs if supported) | Compliance, event logging |
| **Master Time** | Local application time | Good (±ms) | When outstation time unreliable |
| **Hybrid** | DNP3 with fallback | Best effort | General purpose |

### Recommendation

```go
type TimestampConfig struct {
    Source    TimestampSource
    FallbackMs int64  // Fallback after this many ms
}

const (
    TimestampDNP3 TimestampSource = iota
    TimestampMaster
    TimestampHybrid
)

// Convert DNP3 timestamp to time.Time
func ConvertDNP3Time(dnp3Ms uint32, dnp3Days uint16) time.Time {
    epoch := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
    
    // DNP3 days since epoch (2000-01-01)
    days := time.Duration(dnp3Days) * 24 * time.Hour
    
    // Milliseconds within day
    ms := time.Duration(dnp3Ms) * time.Millisecond
    
    return epoch.Add(days + ms)
}
```

---

## Quality Flags

### DNP3 Quality → InfluxDB Tags

| DNP3 Quality | Bit | Influx Tag | Description |
|--------------|-----|------------|-------------|
| ONLINE | 0x00 | quality=online | Normal operation |
| RESTART | 0x01 | quality=restart | Device restarted |
| COMM_LOST | 0x02 | comm_status=lost | Communication failure |
| REMOTE_FORCED | 0x04 | forced=remote | Remote override |
| LOCAL_FORCED | 0x08 | forced=local | Local override |
| OVERRANGE | 0x10 | status=overrange | Value exceeds range |
| REFERENCE_ERR | 0x20 | status=ref_error | Reference error |
| DISCONTINUITY | 0x80 | discontinuity=true | Value jumped |

### Quality Combination Handling

```go
func QualityToTags(quality uint8) map[string]string {
    tags := make(map[string]string)
    
    // Primary quality
    switch {
    case quality&0x80 != 0:
        tags["quality"] = "discontinuity"
    case quality&0x20 != 0:
        tags["quality"] = "error"
    case quality&0x10 != 0:
        tags["quality"] = "overrange"
    case quality&0x08 != 0:
        tags["quality"] = "local_forced"
    case quality&0x04 != 0:
        tags["quality"] = "remote_forced"
    case quality&0x02 != 0:
        tags["quality"] = "comm_lost"
    case quality&0x01 != 0:
        tags["quality"] = "restart"
    default:
        tags["quality"] = "online"
    }
    
    // Additional flags
    if quality&0x02 != 0 {
        tags["comm_status"] = "lost"
    }
    if quality&0x0C != 0 {
        tags["forced"] = "true"
    }
    
    return tags
}
```

---

## Point Mapping

### Configuration Design

```yaml
# point-mappings.yaml
outstations:
  - id: 1024
    name: "RTU-001"
    host: "192.168.1.100"
    port: 20000
    
    points:
      # Binary inputs
      - dnp3:
          group: 1
          variation: 1  # Binary with flags
          index: 0
        influx:
          measurement: "dnp3_points"
          field: "breaker_1_status"
        tags:
          location: "substation-a"
          device: "breaker-1"
          unit: "status"
        deadband: null  # Binary doesn't need deadband
      
      # Analog inputs
      - dnp3:
          group: 30
          variation: 5  # Double precision float
          index: 0
        influx:
          measurement: "dnp3_points"
          field: "bus_voltage"
        tags:
          location: "substation-a"
          device: "bus-1"
          unit: "volts"
        deadband: 0.5  # Report if change > 0.5V
      
      # Counters
      - dnp3:
          group: 20
          variation: 1  # 32-bit counter
          index: 0
        influx:
          measurement: "dnp3_points"
          field: "energy_wh"
        tags:
          location: "substation-a"
          device: "meter-1"
          unit: "watt-hours"
        deadband: 100  # Report if change > 100 Wh
```

### Mapping Engine Interface

```go
type PointMapping struct {
    OutstationID uint16
    Group        uint8
    Variation    uint8
    Index        uint16
    
    InfluxMeasurement string
    InfluxField       string
    Tags              map[string]string
    Deadband          float64
}

type MappingEngine interface {
    // Load mappings from config
    LoadMappings([]PointMapping) error
    
    // Find mapping for DNP3 point
    FindMapping(outstationID uint16, group, variation uint8, index uint16) (*PointMapping, error)
    
    // Convert DNP3 value to InfluxDB point
    MapPoint(point *DNP3Point, mapping *PointMapping) (*InfluxPoint, error)
    
    // Check if value exceeds deadband
    ShouldReport(point *DNP3Point, mapping *PointMapping) bool
}
```

---

## Event Mapping

### Event Detection Flow

```
DNP3 Event (Group 2, 32, etc.)
    │
    ▼
Extract point metadata
    │
    ▼
Find mapping configuration
    │
    ▼
Check deadband
    │
    ├─► Value changed > deadband ──► Create InfluxDB point
    │
    └─► Value not changed ────────► Discard (or log no-change)
```

### Event to InfluxDB Mapping

```go
type DNP3Event struct {
    OutstationID uint16
    Group        uint8
    Variation    uint8
    Index        uint16
    Value        float64
    Time         time.Time
    Quality      uint8
    Class        uint8  // Event class (1, 2, 3)
}

type InfluxPoint struct {
    Measurement string
    Tags        map[string]string
    Fields      map[string]interface{}
    Time        time.Time
}

func (e *DNP3Event) ToInfluxPoint(mapping *PointMapping) *InfluxPoint {
    // Build tags
    tags := make(map[string]string)
    for k, v := range mapping.Tags {
        tags[k] = v
    }
    tags["outstation"] = fmt.Sprintf("%d", e.OutstationID)
    tags["quality"] = QualityToTags(e.Quality)["quality"]
    tags["class"] = fmt.Sprintf("%d", e.Class)
    
    // Build fields
    fields := make(map[string]interface{})
    fields[mapping.InfluxField] = e.Value
    
    // Add raw quality as number
    fields["quality_raw"] = int(e.Quality)
    
    return &InfluxPoint{
        Measurement: mapping.InfluxMeasurement,
        Tags:        tags,
        Fields:      fields,
        Time:        e.Time,
    }
}
```

---

## Data Flow Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    DATA FLOW ARCHITECTURE                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐                                                │
│  │  Outstation │◄──── DNP3 TCP/IP                               │
│  └──────┬──────┘                                                │
│         │                                                        │
│         │ Read Response                                         │
│         ▼                                                        │
│  ┌─────────────┐     ┌─────────────┐     ┌─────────────┐        │
│  │   DNP3      │────►│   Point     │────►│  InfluxDB   │        │
│  │   Parser    │     │   Mapper    │     │   Writer    │        │
│  └─────────────┘     └─────────────┘     └─────────────┘        │
│                           │                                       │
│                           ▼                                       │
│                    ┌─────────────┐                               │
│                    │  Deadband   │                               │
│                    │  Filter     │                               │
│                    └─────────────┘                               │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Batch Writing

### Recommended Strategy

```go
type BatchConfig struct {
    BatchSize    int           // Points per batch (default: 1000)
    FlushInterval time.Duration // Max time between flushes (default: 5s)
}

func (w *Writer) WriteBatch(points []*InfluxPoint) error {
    // Add to buffer
    w.mu.Lock()
    w.buffer = append(w.buffer, points...)
    w.mu.Unlock()
    
    // Check if should flush
    w.mu.Lock()
    shouldFlush := len(w.buffer) >= w.config.BatchSize ||
                   time.Since(w.lastFlush) >= w.config.FlushInterval
    w.mu.Unlock()
    
    if shouldFlush {
        return w.Flush()
    }
    return nil
}
```

---

## Query Patterns

### Common InfluxDB Queries

```sql
-- Get latest value for all points
SELECT LAST(value), * FROM dnp3_points 
WHERE time > now() - 1h 
GROUP BY outstation, point_index

-- Get analog values with quality filter
SELECT * FROM analog_inputs 
WHERE quality = 'online' 
  AND time > now() - 1h

-- Get events by class
SELECT * FROM dnp3_points 
WHERE class = 1 
  AND time > now() - 24h

-- Get values by location
SELECT MEAN(value) FROM dnp3_points 
WHERE location = 'substation-a' 
  AND time > now() - 7d 
GROUP BY time(1h)
```

---

## Schema Recommendations

### Tag vs Field Decisions

| Data | Type | Use as Tag | Reason |
|------|------|------------|--------|
| Outstation ID | uint16 | ✅ Yes | High cardinality, used in WHERE |
| Point Index | uint16 | ✅ Yes | High cardinality, grouping |
| Location | string | ✅ Yes | Low cardinality, filtering |
| Quality | string | ✅ Yes | Filtering |
| Value | float | ❌ No | Aggregation target |
| Timestamp | time | ❌ No | Built-in |
| Unit | string | ✅ Yes | Grouping |

### Retention Policy

```sql
-- Create retention policies
CREATE RETENTION POLICY "raw" ON "dnp3" 
  DURATION 7d 
  REPLICATION 1;

CREATE RETENTION POLICY "hourly" ON "dnp3" 
  DURATION 30d 
  REPLICATION 1 
  DURATION 1h 
  SHARD DURATION 1h 
  DEFAULT;

CREATE RETENTION POLICY "daily" ON "dnp3" 
  DURATION 365d 
  REPLICATION 1 
  DURATION 1d 
  SHARD DURATION 7d;
```

---

## Error Handling

### Common Issues

| Issue | Detection | Recovery |
|-------|-----------|----------|
| InfluxDB unreachable | Write timeout | Buffer locally, retry |
| Point mapping missing | Log warning | Skip point |
| Quality degraded | Quality flag | Tag data |
| Duplicate timestamps | InfluxDB rejection | Deduplicate |
| Buffer overflow | Max buffer size | Drop oldest or fail |

### Circuit Breaker

```go
type CircuitBreaker struct {
    failures    int
    threshold   int
    resetAfter  time.Duration
    lastFailure time.Time
    state       State
}

func (cb *CircuitBreaker) Execute(op func() error) error {
    if cb.state == Open {
        if time.Since(cb.lastFailure) > cb.resetAfter {
            cb.state = HalfOpen
        } else {
            return ErrCircuitOpen
        }
    }
    
    err := op()
    if err != nil {
        cb.failures++
        cb.lastFailure = time.Now()
        if cb.failures >= cb.threshold {
            cb.state = Open
        }
        return err
    }
    
    cb.failures = 0
    cb.state = Closed
    return nil
}
```

---

## Summary

### Key Recommendations

1. **Measurement Model**: Use unified "dnp3_points" measurement
2. **Timestamp Source**: Use DNP3 time with master fallback
3. **Quality Handling**: Convert to tags, preserve raw value
4. **Point Mapping**: External YAML configuration
5. **Deadband**: Filter noise, report only significant changes
6. **Batch Writing**: Buffer and batch for efficiency
7. **Error Handling**: Implement circuit breaker for resilience

### Next Steps

1. Define complete point mapping schema
2. Design deadband calculation per point type
3. Implement mapping engine
4. Test with sample data
5. Benchmark batch writing performance

---

*Recommendations created: 2026-07-25*
*Implementation pending: Requires working DNP3 library*
