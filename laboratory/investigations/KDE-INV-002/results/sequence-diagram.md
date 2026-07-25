# Communication Sequence Diagram

**Investigation**: KDE-INV-002
**Objective**: Document expected Master-Outstation communication flow
**Status**: Theoretical (cannot validate due to missing implementations)

---

## DNP3 Communication Sequence

### TCP Connection Establishment

```
┌─────────────┐                    ┌─────────────┐
│    Master    │                    │  Outstation │
└──────┬──────┘                    └──────┬──────┘
       │                                  │
       │ ═══════ TCP SYN ═════════════►   │
       │                                  │
       │ ═══════ TCP SYN-ACK ══════════►   │
       │                                  │
       │ ═══════ TCP ACK ═════════════►   │
       │                                  │
       │─────── Link Reset Request ────►   │
       │◄─────── Link ACK ─────────────   │
       │                                  │
       │====== Operational Phase ======   │
```

### Complete Master-Outstation Communication

```
┌─────────────┐                    ┌─────────────┐
│    Master    │                    │  Outstation │
└──────┬──────┘                    └──────┬──────┘
       │                                  │
       │ [Connection established]          │
       │                                  │
       │─────── Reset Link Stations ────► │ DLL: Clear FCB
       │◄─────── ACK ─────────────────── │ DLL: Reset confirmed
       │                                  │
       │ [Master requests data]            │
       │                                  │
       │─────── READ(Class 0) ──────────► │ AL: Read all static
       │      [APDU: FIR, FIN, Seq=0]     │
       │                                  │
       │◄─────── RESPONSE ──────────────  │ AL: Current values
       │      [APDU + IIN + Data]         │ IIN: Device status
       │                                  │
       │ [If CON flag set]                │
       │─────── APPLICATION ACK ───────► │
       │                                  │
       │ [Periodic polling]               │
       │                                  │
       │─────── READ(Class 1) ──────────► │ Event data poll
       │◄─────── RESPONSE ──────────────  │ Binary events
       │                                  │
       │─────── READ(Class 2) ──────────► │
       │◄─────── RESPONSE ──────────────  │ Analog events
       │                                  │
       │─────── READ(Class 3) ──────────► │
       │◄─────── RESPONSE ──────────────  │ Counter events
       │                                  │
       │ [Time synchronization]           │
       │                                  │
       │─────── DELAY_MEASURE ─────────► │ Measure delay
       │◄─────── DELAY_RESPONSE ────────  │
       │─────── TIME_SYNC ─────────────► │ Apply correction
       │◄─────── RESPONSE ──────────────  │
       │                                  │
       │ [Control operation]              │
       │                                  │
       │─────── SELECT ────────────────►  │ Reserve control
       │◄─────── RESPONSE ──────────────  │
       │─────── OPERATE ───────────────►  │ Execute control
       │◄─────── RESPONSE ──────────────  │
       │                                  │
       │ [Unsolicited (if enabled)]       │
       │                                  │
       │◄─────── UNSOLICITED ────────────  │ Event notification
       │─────── CONFIRM ────────────────► │
       │                                  │
       │ [Disconnect]                    │
       │ ═══════ TCP FIN ═════════════►   │
       │ ═══════ TCP FIN ═════════════►   │
```

---

## Data Link Layer Frame Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    FRAME ENCODING LAYERS                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  Application Layer (AL)                                          │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ APDU: AppCtrl(1) + FuncCode(1) + Objects(variable)         │ │
│  └────────────────────────────────────────────────────────────┘ │
│                              │                                  │
│                              ▼                                  │
│  Transport Layer (TL)                                           │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ Fragments: TLHdr(1) + Data(≤292 bytes each)               │ │
│  │ Multiple fragments for large messages                       │ │
│  └────────────────────────────────────────────────────────────┘ │
│                              │                                  │
│                              ▼                                  │
│  Data Link Layer (DLL)                                          │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ 0x05 0x64 | Len | Ctrl | Dest(2) | Src(2) | Data | CRC   │ │
│  │   Sync   | (1) |  (1)  |   (2)    |  (2)   | (N)  | (2N)  │ │
│  └────────────────────────────────────────────────────────────┘ │
│                              │                                  │
│                              ▼                                  │
│  TCP/IP Stack                                                     │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ TCP Segment → IP Packet → Ethernet Frame                    │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## TCP Port Usage

| Port | Usage | Direction |
|------|-------|-----------|
| 20000 | Default DNP3 port | Master → Outstation |
| 20001+ | Additional outstations | Master → Outstation |

---

## Sequence Number Management

### Application Sequence (4-bit, 0-15)

```
Master:                         Outstation:
┌──────────┐                    ┌──────────┐
│ Seq: 0   │──── READ ────────► │          │
│          │                    │          │
│          │◄─── RESP(0) ──────│          │
│          │                    │          │
│ Seq: 1   │──── READ ────────► │          │
│          │                    │          │
│          │◄─── RESP(1) ──────│          │
└──────────┘                    └──────────┘

Note: Sequence must match between request and response
```

### Transport Sequence (6-bit, 0-63)

```
Fragment 1: FIR=1, FIN=0, Seq=0
Fragment 2: FIR=0, FIN=0, Seq=1
Fragment 3: FIR=0, FIN=1, Seq=2

Sequence increments for each fragment
Resets for new message
```

---

## Error and Recovery Sequences

### Timeout Recovery

```
Master:                         Outstation:
┌──────────┐                    ┌──────────┐
│          │──── READ ────────► │          │
│          │                    │          │
│ [TIMEOUT]│                    │          │
│          │                    │          │
│ Retry 1  │──── READ ────────► │          │
│ (same    │                    │          │
│  seq)    │                    │          │
│          │                    │          │
│          │◄─── RESP ─────────│          │
└──────────┘                    └──────────┘
```

### Link Reset on Error

```
Master:                         Outstation:
┌──────────┐                    ┌──────────┐
│          │──── RESET ───────► │          │
│          │                    │          │
│          │◄─── NACK ─────────│ (busy)   │
│          │                    │          │
│          │──── RESET ───────► │          │
│          │                    │          │
│          │◄─── ACK ──────────│ (ready)   │
└──────────┘                    └──────────┘
```

---

## Unsolicited Response Sequence

```
Master:                         Outstation:
┌──────────┐                    ┌──────────┐
│          │                    │ [Event    │
│          │                    │  detected]│
│          │                    │          │
│          │◄─── UNSOLICITED ──│          │
│          │    [CON=1]        │          │
│          │                    │          │
│ CONFIRM  │───── ACK ────────► │          │
│          │                    │          │
└──────────┘                    └──────────┘
```

---

## Observed Issues with tamzrod/dnp3

| Issue | Location | Impact |
|-------|----------|--------|
| No TCP transport | master.go | Cannot establish connection |
| No Outstation | N/A | No device to communicate with |
| TransportHandler interface | master.go:160 | No concrete implementation |
| No connection state | master.go | No TCP connection management |

---

## Conclusion

The theoretical sequence is well-documented in IEEE 1815-2012 and the tamzrod/dnp3 protocol documentation. However, the library lacks concrete implementations for:

1. TCP transport layer
2. Outstation role
3. Connection state management
4. Full application object encoding/decoding

This sequence diagram serves as the target behavior for library development.

---

*Document created: 2026-07-25*
*Evidence reference: E002*
