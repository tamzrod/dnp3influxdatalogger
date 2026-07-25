# Packet Flow Summary

**Investigation**: KDE-INV-002
**Objective**: Document byte-level packet structure for DNP3 communication
**Status**: Theoretical - based on library analysis and protocol docs

---

## Packet Overview

DNP3 communication involves three protocol layers, each adding its own header:

```
┌─────────────────────────────────────────────────────────────────┐
│                         PACKET STRUCTURE                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │  TCP/IP Header (20-60 bytes)                               │   │
│  │  - Source/Dest IP                                          │   │
│  │  - Source/Dest Port                                        │   │
│  │  - Sequence numbers                                        │   │
│  │  - Flags                                                   │   │
│  └───────────────────────────────────────────────────────────┘   │
│                              │                                  │
│                              ▼                                  │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │  DLL Frame (10-302 bytes)                                  │   │
│  │  - Sync (0x05 0x64)                                       │   │
│  │  - Length (1 byte)                                         │   │
│  │  - Control (1 byte)                                        │   │
│  │  - Destination (2 bytes)                                   │   │
│  │  - Source (2 bytes)                                         │   │
│  │  - Data (0-292 bytes)                                      │   │
│  │  - CRC (2 bytes per 16-bit quantity)                       │   │
│  └───────────────────────────────────────────────────────────┘   │
│                              │                                  │
│                              ▼                                  │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │  TL Fragment (1-292 bytes)                                 │   │
│  │  - TL Header (1 byte): FIR, FIN, Sequence                  │   │
│  │  - Data (0-291 bytes)                                      │   │
│  └───────────────────────────────────────────────────────────┘   │
│                              │                                  │
│                              ▼                                  │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │  AL APDU (2-292 bytes)                                     │   │
│  │  - App Control (1 byte): FIR, FIN, CON, UNS, Seq           │   │
│  │  - Function Code (1 byte)                                  │   │
│  │  - Objects (0-290 bytes)                                   │   │
│  └───────────────────────────────────────────────────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Complete Packet Examples

### Example 1: Reset Link Stations (Master → Outstation)

```
TCP/IP Header
├── Source IP: 192.168.1.100
├── Source Port: 54321
├── Dest IP: 192.168.1.200
└── Dest Port: 20000

DLL Frame (14 bytes)
├── Sync:        05 64           # DNP3 sync bytes
├── Length:      05              # 5 bytes: Ctrl+Dest+Src
├── Control:     C4              # DIR=1, PRM=1, FCV=1, FC=4 (RESET)
├── Dest:        04 00           # 1024 (0x0400) - Outstation address
├── Src:         00 00           # 0 - Master address
├── CRC1:        XX XX           # CRC for Length+Control
├── CRC2:        XX XX           # CRC for Dest
└── CRC3:        XX XX           # CRC for Src

Data Link Data: Empty (no user data)

Hex Dump:
05 64 05 C4 04 00 00 00 XX XX XX XX XX XX XX XX
```

### Example 2: Link ACK (Outstation → Master)

```
DLL Frame (14 bytes)
├── Sync:        05 64           # DNP3 sync bytes
├── Length:      05              # 5 bytes
├── Control:     00              # DIR=0, PRM=0, FC=0 (ACK)
├── Dest:        00 00           # Master address
├── Src:         04 00           # 1024 - Outstation address
├── CRC1:        XX XX
├── CRC2:        XX XX
└── CRC3:        XX XX

Hex Dump:
05 64 05 00 00 00 04 00 XX XX XX XX XX XX XX XX
```

### Example 3: READ Class 0 (Master → Outstation)

```
TCP/IP Header (omitted)

DLL Frame (24 bytes)
├── Sync:        05 64
├── Length:      0F              # 15 bytes: Ctrl+Dest+Src+Data
├── Control:     C4              # DIR=1, PRM=1, FC=4 (Confirmed)
├── Dest:        04 00           # Outstation 1024
├── Src:         00 00           # Master
├── Data:        (see below)
├── CRCs:        XX XX ...

Data Link Data (9 bytes):
├── TL Header:   C0              # FIR=1, FIN=1, Seq=0
└── AL APDU:    (8 bytes)
    ├── AppCtrl:  C0             # FIR=1, FIN=1, Seq=0
    ├── FuncCode:  02             # READ
    └── Objects:   3C 01 07 00   # Group 60 Var 1, 7 qualifiers
                            # (All data, all qualifiers)

Hex Dump:
05 64 0F C4 04 00 00 00 C0 C0 02 3C 01 07 00 XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX
```

### Example 4: READ Response (Outstation → Master)

```
DLL Frame (variable, example: 38 bytes)
├── Sync:        05 64
├── Length:      21              # 33 bytes
├── Control:     44              # DIR=0, PRM=0, FC=4 (Confirmed Data)
├── Dest:        00 00           # Master
├── Src:         04 00           # Outstation 1024
├── Data:        (see below)
└── CRCs:        XX XX ...

Data Link Data (28 bytes):
├── TL Header:   C0              # FIR=1, FIN=1, Seq=0
└── AL APDU:    (27 bytes)
    ├── AppCtrl:  C0             # FIR=1, FIN=1, Seq=0
    ├── FuncCode:  00             # RESPONSE
    ├── IIN:       00 00          # No issues
    └── Objects:   (binary inputs example)
        ├── ObjHdr:  01 00        # Group 1, Variation 0 (with flags)
        │                          # Qualifier: 00 (index prefix, 1 byte index)
        ├── Prefix:  08           # 8 points
        ├── Range:   00 00 00 00  # Range: index 0-0 (4 bytes)
        └── Data:    (point values)
            ├── P0:    01 81     # Value=1, ONLINE+RESTART
            ├── P1:    00 01     # Value=0, RESTART only
            └── ...

Hex Dump:
05 64 21 44 00 00 04 00 C0 C0 00 00 00 01 00 08 00 00 00 00 01 81 00 01 XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX XX
```

---

## Control Byte Breakdown

### Master → Outstation (Primary)

```
Bit:     7     6     5     4     3     2     1     0
Name:    DIR   PRM   FCB   FCB   FCB   FCV   DFC   RES
         (1)   (1)   (1)   (1)   (1)   (1)   (1)   (0)

Value:   1     1     x     x     x     1     0     0

FCB (Frame Count Bit):
- Toggles on each confirmed frame
- Echoed in response

FCV (Frame Count Bit Valid):
- 1 = FCB is meaningful
- 0 = FCB ignored
```

### Outstation → Master (Secondary)

```
Bit:     7     6     5     4     3     2     1     0
Name:    DIR   PRM   FCB   RES   RES   RES   DFC   RES
         (0)   (0)   (1)   (0)   (0)   (0)   (1)   (0)

- FCB echoes Master's FCB for confirmed data
- DFC=1 when outstation is busy
```

---

## Application Control Breakdown

```
Bit:     7     6     5     4     3     2     1     0
Name:    FIR   FIN   CON   UNS   SEQ   SEQ   SEQ   SEQ

FIR: First Fragment (1=yes)
FIN: Final Fragment (1=yes)
CON: Confirmation Required (1=yes)
UNS: Unsolicited (1=unsolicited response)
SEQ: Sequence Number (4 bits, 0-15)
```

---

## Transport Header Breakdown

```
Bit:     7     6     5     4     3     2     1     0
Name:    FIR   FIN   SEQ   SEQ   SEQ   SEQ   SEQ   SEQ

FIR: First Fragment (1=yes)
FIN: Final Fragment (1=yes)
SEQ: Sequence Number (6 bits, 0-63)
```

---

## Fragmentation Flow

### Single Fragment (FIR=1, FIN=1)

```
┌─────────────────────────────────────┐
│  TL Header: 0xC0                    │
│  (FIR=1, FIN=1, Seq=0)              │
├─────────────────────────────────────┤
│  Data (≤291 bytes)                  │
└─────────────────────────────────────┘
```

### Multi-Fragment Message

```
Fragment 1:
┌─────────────────────────────────────┐
│  TL Header: 0x80                    │
│  (FIR=1, FIN=0, Seq=0)              │
├─────────────────────────────────────┤
│  Data (up to 291 bytes)             │
└─────────────────────────────────────┘
            │
            ▼
Fragment 2:
┌─────────────────────────────────────┐
│  TL Header: 0x41                    │
│  (FIR=0, FIN=1, Seq=1)              │
├─────────────────────────────────────┤
│  Data (up to 291 bytes)             │
└─────────────────────────────────────┘
```

---

## CRC Calculation

### CRC-16-DNP Polynomial

```
x^16 + x^13 + x^12 + x^11 + x^10 + x^8 + x^6 + x^5 + x^2 + 1
= 0x2F63 (reversed: 0xA6BC)
```

### CRC Position in Frame

```
┌─────────┬─────────┬─────────┬─────────┬─────────┬────────┬────────┐
│ 0x05    │ 0x64    │ Length  │ Control │ Dest    │ Src    │ CRC1   │
│ (sync)  │ (sync)  │         │         │         │        │        │
└─────────┴─────────┴─────────┴─────────┴─────────┴────────┴────────┘
                                         ▲
                                         │
                                    CRC covers
                                 Length + Control
```

### CRC Calculation Example

```go
// From internal/dll/crc/crc16.go
func CRC16(data []byte) uint16 {
    // CRC-16-DNP implementation
    // - LSB first
    // - Initial value: 0x0000
    // - XOR out: 0xFFFF
}
```

---

## Summary: Packet Sizes

| Message Type | Min Bytes | Max Bytes |
|-------------|-----------|-----------|
| Reset Link | 14 | 14 |
| ACK | 14 | 14 |
| Read Request | 14 | 24 |
| Read Response | 14 | 302 |
| Control | 14 | 24 |
| Unsolicited | 14 | 302 |

---

## Conclusion

The packet structure is well-documented in the tamzrod/dnp3 library through:

1. `internal/dll/frame/frame.go` - DLL frame encoding/decoding
2. `internal/tl/transport.go` - TL fragmentation/reassembly
3. `internal/al/application.go` - AL APDU structures
4. `docs/protocol/dnp3/*.md` - Protocol specifications

However, **no concrete packet captures** exist because the library cannot establish TCP connections.

---

*Document created: 2026-07-25*
*Evidence reference: E002*
