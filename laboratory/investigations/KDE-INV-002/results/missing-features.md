# Missing Feature Register

**Investigation**: KDE-INV-002
**Objective**: Document all missing capabilities in tamzrod/dnp3
**Status**: Complete inventory

---

## Missing Features Inventory

### Priority 1: Critical (Blocking)

| ID | Feature | Component | Description | Impact | Workaround |
|----|---------|-----------|-------------|--------|------------|
| M001 | TCP Transport Layer | Master | TCP client for connecting to outstations | Cannot establish any connection | Use reference implementation |
| M002 | TCP Listener | Outstation | TCP server for accepting connections | Cannot create test peer | Use opendnp3 or qTester |
| M003 | Outstation Package | Library | Complete outstation implementation | Cannot test communication | N/A |
| M004 | Object Encoding | AL | Encode point data to bytes | Cannot build responses | Hardcode test data |
| M005 | Object Decoding | AL | Decode bytes to point data | Cannot parse requests | Hardcode test data |

### Priority 2: High (Significant)

| ID | Feature | Component | Description | Impact | Workaround |
|----|---------|-----------|-------------|--------|------------|
| M006 | Connection Manager | Master | TCP connection lifecycle | Manual socket handling | Manual implementation |
| M007 | Database Abstraction | Outstation | Point storage and retrieval | Cannot store point data | In-memory map |
| M008 | Event Detection | Outstation | Detect point value changes | Cannot generate events | Manual detection |
| M009 | Event Buffers | Outstation | Store pending events | Cannot buffer events | External storage |
| M010 | Unsolicited Responses | Outstation | Push events to master | No event-driven comm | Polling only |

### Priority 3: Medium (Important)

| ID | Feature | Component | Description | Impact | Workaround |
|----|---------|-----------|-------------|--------|------------|
| M011 | Polling Scheduler | Master | Automatic periodic polling | Manual polling | Timer-based loop |
| M012 | Response Parsing | Master | Full AL response parsing | Limited data extraction | Manual parsing |
| M013 | Time Synchronization | Both | DNP3 time sync (FC/LC) | No time sync | External sync |
| M014 | Application Confirm | Master | Send application confirmations | Manual handling | Not needed for basic |
| M015 | Link Reset Handler | Outstation | Handle RESET_LINK_STATIONS | No link reset | Use reference impl |

### Priority 4: Low (Nice to Have)

| ID | Feature | Component | Description | Impact | Workaround |
|----|---------|-----------|-------------|--------|------------|
| M016 | Reconnect Logic | Master | Automatic reconnect | Manual reconnect | External logic |
| M017 | Keepalive | Both | TCP keepalive | Connection may die | External monitoring |
| M018 | Serial Transport | Both | RS-232/RS-485 support | TCP only | N/A |
| M019 | Secure Authentication | SA | IEEE 1815-2012 SA | No encryption | Disable SA |
| M020 | File Transfer | AL | File read/write | Not needed | N/A |
| M021 | Configuration | Both | Runtime config reload | Restart required | Hardcoded config |
| M022 | Logging | Both | Structured logging | Debug difficulty | Print statements |
| M023 | Metrics | Both | Operational metrics | No observability | External monitoring |

---

## Feature Dependencies

```
TCP Transport (M001)
    │
    ├── Connection Manager (M006)
    │       │
    │       └── Reconnect Logic (M016)
    │
    └── Used by:
            ├── Master Poll
            └── Master Control

Outstation (M003)
    │
    ├── Database (M007)
    │       │
    │       ├── Object Encoding (M004)
    │       │
    │       └── Event Detection (M008)
    │               │
    │               └── Event Buffers (M009)
    │
    ├── TCP Listener (M002)
    │
    ├── Unsolicited Responses (M010)
    │       │
    │       └── Event Detection (M008)
    │
    ├── Link Reset Handler (M015)
    │
    ├── Application Confirm (M014)
    │       (used by Master)
    │
    └── Time Synchronization (M013)
            │
            └── Used by Master
```

---

## Implementation Order Recommendation

### Phase 1: Basic Communication (Weeks 1-2)

1. **M002** - TCP Listener (Outstation)
2. **M001** - TCP Transport (Master)
3. **M004** - Object Encoding
4. **M005** - Object Decoding

*Result*: Basic point read/write works

### Phase 2: Full Master (Weeks 3-4)

5. **M011** - Polling Scheduler
6. **M012** - Response Parsing
7. **M006** - Connection Manager

*Result*: Master polls automatically

### Phase 3: Full Outstation (Weeks 5-6)

8. **M007** - Database Abstraction
9. **M015** - Link Reset Handler
10. **M008** - Event Detection
11. **M009** - Event Buffers

*Result*: Outstation tracks point data

### Phase 4: Event Communication (Weeks 7-8)

12. **M010** - Unsolicited Responses
13. **M014** - Application Confirm

*Result*: Event-driven communication

### Phase 5: Advanced Features (Weeks 9+)

14. **M013** - Time Synchronization
15. **M016** - Reconnect Logic
16. **M017** - Keepalive

*Result*: Production-ready

---

## API Gaps

### Missing Public API

| Current API | Missing | Example |
|-------------|---------|---------|
| `master.NewMaster()` | `master.Dial()` | `m := master.Dial("tcp", "192.168.1.100:20000")` |
| `master.AddOutstation()` | Event callbacks | `m.OnData(func(data *PointData){})` |
| N/A | Outstation API | `s := outstation.New(config)` |
| N/A | Database API | `db.SetPoint(0, BinaryInput{Value: true})` |
| N/A | Event API | `outstation.OnEvent(func(e *Event){})` |

### Interface Gaps

| Needed Interface | Purpose |
|------------------|---------|
| `Transport` | Abstract network transport |
| `Database` | Abstract point storage |
| `EventHandler` | Event callback interface |
| `ControlHandler` | Control callback interface |

---

## Protocol Feature Gaps

### Required Object Groups

| Group | Name | Required For | Status |
|-------|------|--------------|--------|
| 1 | Binary Input | Basic DI | ❌ Missing |
| 2 | Binary Input Event | Event detection | ❌ Missing |
| 10 | Binary Output | Control output | ❌ Missing |
| 11 | Binary Output Event | Control feedback | ❌ Missing |
| 20 | Counter | Basic counter | ❌ Missing |
| 21 | Counter Event | Counter changes | ❌ Missing |
| 30 | Analog Input | Basic AI | ❌ Missing |
| 32 | Analog Input Event | Analog changes | ❌ Missing |
| 40 | Analog Output | Control output | ❌ Missing |
| 60 | Class | Class data | ❌ Missing |

### Required Function Codes

| Code | Name | Implementation |
|------|------|----------------|
| 1 | CONFIRM | Master: Send ACK to unsolicited |
| 2 | READ | Both: Read data |
| 3 | WRITE | Master: Write config |
| 4 | SELECT | Master: Reserve control |
| 5 | OPERATE | Master: Execute control |
| 6 | DIRECT_OPERATE | Master: Direct control |
| 7 | DIRECT_NO_ACK | Master: Fire-and-forget |
| 14 | FREEZE | Master: Freeze counters |
| 20 | ENABLE_UNSOL | Master: Enable events |
| 21 | DISABLE_UNSOL | Master: Disable events |
| 22 | ASSIGN_CLASS | Master: Assign classes |
| 30 | DELAY_MEASURE | Master: Measure delay |
| 31 | CLOCK_SYNC | Master: Time sync (FC) |
| 33 | CLOCK_SYNC | Master: Time sync (LC) |

---

## Testing Gaps

### Missing Test Infrastructure

| Gap | Impact |
|-----|--------|
| No integration tests | Cannot verify communication |
| No outstation test harness | Cannot test Master |
| No master test harness | Cannot test Outstation |
| No conformance tests | Cannot verify protocol |
| No network tests | Cannot verify TCP handling |

---

## Documentation Gaps

| Gap | Description | Priority |
|-----|-------------|----------|
| No usage examples | How to use the library | High |
| No API documentation | Public API not documented | High |
| No getting started | Tutorial for new users | Medium |
| No architecture docs | Design decisions | Medium |
| No testing docs | How to test | Low |

---

## Summary Statistics

| Category | Count | Priority Average |
|----------|-------|------------------|
| Critical | 5 | 1.0 |
| High | 5 | 2.0 |
| Medium | 5 | 3.0 |
| Low | 8 | 4.0 |
| **Total** | **23** | **2.4** |

---

## Conclusion

The tamzrod/dnp3 library has significant missing features that prevent basic DNP3 communication:

1. **No network layer** - Cannot connect
2. **No outstation** - No peer device
3. **No object handling** - Cannot encode/decode data

The library is approximately **25% complete** for basic Master-Outstation communication.

---

*Document created: 2026-07-25*
*Evidence reference: E004*
