# Library Capability Matrix

**Investigation**: KDE-INV-002
**Objective**: Document tamzrod/dnp3 library capabilities
**Status**: Complete assessment

---

## Capability Overview

| Layer | Component | Capability | Status | Evidence |
|-------|-----------|------------|--------|----------|
| **AL** | APDU Encoding | Basic APDU creation | ✅ Done | `internal/al/application.go:89-101` |
| **AL** | APDU Decoding | Basic APDU parsing | ✅ Done | `internal/al/application.go:145-158` |
| **AL** | Function Codes | Function code constants | ✅ Done | `internal/al/function_codes.go` |
| **AL** | IIN Handling | Internal indication encoding | ✅ Done | `internal/al/application.go:188-253` |
| **AL** | Response Building | Response with IIN | ✅ Done | `internal/al/application.go:274-296` |
| **AL** | Object Encoding | Object header encoding | ❌ Missing | Not implemented |
| **AL** | Object Decoding | Object data parsing | ❌ Missing | Not implemented |
| **AL** | Variation Support | Point data formats | ❌ Missing | Not implemented |
| **DLL** | Frame Encoding | Complete frame encoding | ✅ Done | `internal/dll/frame/frame.go:162-227` |
| **DLL** | Frame Decoding | Complete frame decoding | ✅ Done | `internal/dll/frame/frame.go:229-338` |
| **DLL** | CRC-16-DNP | CRC calculation | ✅ Done | `internal/dll/crc/crc16.go` |
| **DLL** | Link Control | Control byte handling | ✅ Done | `internal/dll/frame/frame.go:88-160` |
| **DLL** | Address Handling | Source/Dest addresses | ✅ Done | `internal/dll/frame/frame.go:74-86` |
| **DLL** | Broadcast | Broadcast address detection | ✅ Done | `internal/dll/frame/frame.go:359-365` |
| **TL** | Fragmentation | Multi-fragment support | ✅ Done | `internal/tl/transport.go:153-231` |
| **TL** | Reassembly | Fragment reassembly | ✅ Done | `internal/tl/transport.go:73-151` |
| **TL** | Sequence Tracking | Sequence number validation | ✅ Done | `internal/tl/transport.go:100-141` |
| **TL** | Fragment Decoding | Fragment parsing | ✅ Done | `internal/tl/transport.go:233-254` |
| **Master** | State Machine | Master states | ✅ Done | `internal/master/master.go:27-52` |
| **Master** | Configuration | Config struct | ✅ Done | `internal/master/master.go:131-147` |
| **Master** | Outstation Registry | Track outstations | ✅ Done | `internal/master/master.go:205-234` |
| **Master** | Poll Building | Read request building | ✅ Done | `internal/master/master.go:432-457` |
| **Master** | Control Building | Control request building | ✅ Done | `internal/master/master.go:459-496` |
| **Master** | Retry Logic | Timeout handling | ⚠️ Partial | `internal/master/master.go:360-393` |
| **Master** | TCP Transport | Network connection | ❌ Missing | No implementation |
| **Master** | Unsolicited | Handle unsolicited | ⚠️ Partial | `internal/master/master.go:521-536` |
| **Master** | Time Sync | Time synchronization | ❌ Missing | Not implemented |
| **Master** | Polling Loop | Automatic polling | ❌ Missing | Manual only |
| **Outstation** | Database | Point storage | ❌ Missing | Not implemented |
| **Outstation** | Request Handling | Parse requests | ❌ Missing | Not implemented |
| **Outstation** | Response Building | Build responses | ❌ Missing | Not implemented |
| **Outstation** | Event Detection | Change detection | ❌ Missing | Not implemented |
| **Outstation** | Event Buffers | Event storage | ❌ Missing | Not implemented |
| **Outstation** | Unsolicited | Push events | ❌ Missing | Not implemented |
| **Outstation** | Control Execution | Execute controls | ❌ Missing | Not implemented |
| **Outstation** | TCP Listener | Network listening | ❌ Missing | Not implemented |
| **SA** | Session Management | Secure auth sessions | ❌ Missing | Skeleton only |
| **SA** | Challenge/Response | Authentication | ❌ Missing | Not implemented |
| **SA** | Key Management | Encryption keys | ❌ Missing | Not implemented |

---

## Detailed Capability Assessment

### Application Layer (al) - 6/10 (60%)

| Capability | Status | Implementation | Notes |
|------------|--------|----------------|-------|
| APDU Structure | ✅ | `APDU` struct | Basic header + data |
| AppControl | ✅ | `AppControl` struct | FIR, FIN, CON, UNS, Seq |
| Function Codes | ✅ | Constants | 1-64 master, 0-1 response |
| IIN Structure | ✅ | `IIN` struct | 16 flags across 2 bytes |
| Request Creation | ✅ | `NewRequest()` | Basic request building |
| Response Creation | ✅ | `NewResponse()` | Response with IIN |
| Unsolicited | ✅ | `NewUnsolicited()` | UNS flag set |
| **Object Encoding** | ❌ | N/A | Group/Variation/VLQ |
| **Object Decoding** | ❌ | N/A | Point data parsing |
| **Variation Handling** | ❌ | N/A | Format-specific data |

### Data Link Layer (dll) - 6/6 (100%)

| Capability | Status | Implementation | Notes |
|------------|--------|----------------|-------|
| Frame Structure | ✅ | `Frame` struct | Complete structure |
| Control Byte | ✅ | `Control` struct | DIR, PRM, FCB, FCV, DFC |
| Sync Bytes | ✅ | Constants | 0x05 0x64 |
| CRC-16-DNP | ✅ | `crc16.go` | Full implementation |
| Address Handling | ✅ | uint16 | Big-endian |
| Broadcast | ✅ | `IsBroadcast()` | 0xFFFF detection |

### Transport Layer (tl) - 4/4 (100%)

| Capability | Status | Implementation | Notes |
|------------|--------|----------------|-------|
| Fragmentation | ✅ | `Fragmentize()` | Multi-fragment support |
| Reassembly | ✅ | `Reassembler` | Buffer + sequence |
| Header | ✅ | `Fragment` struct | FIR, FIN, Seq (6-bit) |
| Validation | ✅ | `ValidateFragment()` | Sequence checking |

### Master (master) - 7/13 (54%)

| Capability | Status | Implementation | Notes |
|------------|--------|----------------|-------|
| State Machine | ✅ | `State` enum | 6 states |
| Configuration | ✅ | `Config` struct | Timeout, retries |
| Outstation Registry | ✅ | `Outstation` map | In-memory |
| Poll Types | ✅ | `PollType` enum | 7 types |
| Poll Building | ✅ | `buildPollRequest()` | Read requests |
| Control Building | ✅ | `buildControlRequest()` | Control APDUs |
| Retry Logic | ⚠️ | `sendWithRetry()` | Untested |
| **TCP Transport** | ❌ | N/A | Critical missing |
| **Connection Mgmt** | ❌ | N/A | No socket handling |
| **Link Reset** | ❌ | N/A | No DLL frame sending |
| **Response Parsing** | ⚠️ | `processResponse()` | Partial |
| **Time Sync** | ❌ | N/A | No delay measure |
| **Auto Polling** | ❌ | N/A | Manual only |

### Outstation - 0/10 (0%)

| Capability | Status | Implementation | Notes |
|------------|--------|----------------|-------|
| **Database** | ❌ | N/A | Critical missing |
| **TCP Listener** | ❌ | N/A | Critical missing |
| **Request Handling** | ❌ | N/A | No AL parsing |
| **Response Building** | ❌ | N/A | No data serialization |
| **Event Detection** | ❌ | N/A | No change tracking |
| **Event Buffers** | ❌ | N/A | No event storage |
| **Unsolicited** | ❌ | N/A | No push mechanism |
| **Control Execution** | ❌ | N/A | No SELECT/OPERATE |
| **Time Management** | ❌ | N/A | No time sync |
| **IIN Handling** | ❌ | N/A | No status flags |

---

## Test Coverage

| Package | Test Files | Coverage |
|---------|------------|----------|
| al | 1 | Unknown |
| dll/frame | 1 | Unknown |
| dll/crc | 1 | Unknown |
| tl | 1 | Unknown |
| master | 1 | Unknown |
| sa | 1 | Unknown |

*No test execution performed during this investigation.*

---

## Dependency Analysis

```
go.mod dependencies:
├── (none listed - clean implementation)
```

The library has minimal dependencies, which is good for embedded use.

---

## Protocol Conformance

### IEEE 1815-2012 Compliance

| Section | Requirement | Implementation |
|---------|-------------|----------------|
| 5.2 | Frame Format | ✅ Complete |
| 5.3 | Addressing | ✅ Complete |
| 5.4 | Data Link Functions | ⚠️ Partial |
| 6 | Transport Layer | ✅ Complete |
| 7 | Application Layer | ⚠️ Partial |
| 7.2 | Function Codes | ⚠️ Partial |
| 7.3 | Object Types | ❌ Missing |
| 8 | Master Station | ⚠️ Partial |
| 9 | Outstation | ❌ Missing |

---

## Gap Summary

### Critical Gaps (Blocking)

1. **TCP Transport** - Cannot establish any communication
2. **Outstation Implementation** - No peer device
3. **Object Encoding/Decoding** - Cannot encode/decode point data

### High Priority Gaps

4. **Connection Management** - TCP socket handling
5. **Database Abstraction** - Point storage
6. **Event System** - Change detection

### Medium Priority Gaps

7. **Auto Polling** - Scheduled polling loop
8. **Response Parsing** - Full AL object parsing
9. **Time Synchronization** - Time sync support

### Low Priority Gaps

10. **Secure Authentication** - SA (can use without)
11. **File Transfer** - Not needed for basic operation
12. **Serial Transport** - TCP sufficient for investigation

---

## Conclusion

The tamzrod/dnp3 library provides solid implementations for:
- Data Link Layer (frame encoding/decoding)
- Transport Layer (fragmentation/reassembly)
- Basic Application Layer structures
- Basic Master logic framework

The library is **not functional** for actual communication due to:
- Missing TCP transport
- Missing Outstation implementation
- Incomplete object handling

**Overall Capability**: ~45% of what's needed for basic DNP3 Master-Outstation communication

---

*Document created: 2026-07-25*
*Evidence reference: E001, E003*
