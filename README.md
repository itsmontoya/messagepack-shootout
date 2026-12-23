# messagepack-shootout

A fair, apples-to-apples Go MessagePack benchmark shootout comparing [`github.com/itsmontoya/messagepack`](https://github.com/itsmontoya/messagepack) `v0.5.0` against the major Go MessagePack libraries.

## Environment & Library Versions

- **Hardware:** Apple M3
- **OS/Arch:** `darwin/arm64`
- **Go:** `go1.27.3`

| Library | Version | Approach | `unsafe` | External Deps | Streaming (`io.Reader`/`io.Writer`) |
| --- | --- | --- | --- | --- | --- |
| `github.com/itsmontoya/messagepack` | `v0.3.0` | Zero-`unsafe` stdlib reflection + optional typed `Encodee`/`Decodee` hooks | No | None (stdlib only) | Yes (`Encoder`/`Decoder`, `Writer`/`Reader`, no read-ahead) |
| `github.com/vmihailenco/msgpack/v5` | `v5.4.1` | Cached reflection | No | `tagparser/v2` | Yes (`Encoder`/`Decoder`) |
| `github.com/shamaton/msgpack/v2` | `v2.4.6` | Cached reflection | Yes | None (runtime) | Yes (`MarshalWrite`/`UnmarshalRead`) |
| `github.com/ugorji/go/codec` | `v1.3.2` | Cached reflection (`MsgpackHandle`) | Optional/limited | None (runtime) | Yes (`Encoder`/`Decoder`) |
| `github.com/tinylib/msgp` | `v1.6.5` | Code-gen style typed methods (written inline in this harness) | Yes (`UnsafeString`, zero-copy keys) | `philhofer/fwd` | Yes (`msgp.Writer`/`msgp.Reader`) |

> **Note:** `itsmontoya_Typed` uses hand-written `EncodeMessagePack`/`DecodeMessagePack` hooks on wrapper types (`SmallStructTyped`, `DomainStructTyped`), while `tinylib_Msgp` uses matching `msgp`-style generated methods directly on `SmallStruct`/`DomainStruct` plus helper functions for slices and maps. None of the structs use tags because all five libraries match exported Go field names by default.

## Benchmark Methodology

- **Reuse & timer discipline:** Every benchmark reuses buffers, encoders, decoders, and decode destinations outside the timed loop, calls `b.ResetTimer()` immediately before `for i := 0; i < b.N; i++`, reports allocations via `b.ReportAllocs()`, sets throughput via `b.SetBytes(int64(len(wire)))`, and assigns results to package-level sinks.
- **Slice-header boxing on `Encode(slice)`:** Benchmarks pass `[]int64` and `[]string` by value (`enc.Encode(src)`) to match standard Go `Encode(any)` usage. Boxing a 24-byte slice header into an `any` interface value costs `24 B / 1 alloc` (vs. `0 allocs` if passed as `&src`). Structs (`&src`), maps (reference types), and typed `tinylib_Msgp` helpers do not incur this interface-header allocation.
- **Streaming setup:** `opaqueWriter` and `opaqueReader` wrap `io.Discard` / `*bytes.Buffer` and `*bytes.Reader` so codecs exercise true `io.Writer` / `io.Reader` streaming paths rather than type-asserting concrete in-memory buffer types.
- **Correctness guarantees:** `go test -count=1 -race ./...` validates cross-codec wire compatibility, round-trip value equivalence, trailing-byte rejection on `msgp` collection helpers, `opaqueWriter` byte counting, and 2-iteration destination-reuse semantics across all benchmarked libraries and payloads.

## Results

All numbers below are **medians across 5 runs** (`-count=5`). Lower is better for `ns/op`, `B/op`, and `allocs/op`; higher is better for `MB/s`.

### Structs

#### `SmallStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 82.08 | 1084.34 | 0 | 0 |
| `itsmontoya_Typed` | 59.99 | 1483.67 | 0 | 0 |
| `vmihailenco` | 136.20 | 653.26 | 0 | 0 |
| `shamaton` | 141.40 | 629.35 | 144 | 2 |
| `ugorji` | 91.91 | 968.39 | 0 | 0 |
| `tinylib_Msgp` | 31.52 | 2823.63 | 0 | 0 |

#### `SmallStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 151.80 | 586.18 | 40 | 2 |
| `itsmontoya_Typed` | 129.60 | 686.74 | 40 | 2 |
| `vmihailenco` | 260.60 | 341.57 | 40 | 2 |
| `shamaton` | 127.80 | 696.26 | 72 | 3 |
| `ugorji` | 177.60 | 501.20 | 40 | 2 |
| `tinylib_Msgp` | 47.41 | 1877.31 | 40 | 2 |

#### `DomainStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 152.00 | 1124.90 | 0 | 0 |
| `itsmontoya_Typed` | 118.20 | 1446.83 | 0 | 0 |
| `vmihailenco` | 281.90 | 606.64 | 24 | 1 |
| `shamaton` | 288.70 | 592.29 | 272 | 4 |
| `ugorji` | 167.40 | 1021.29 | 0 | 0 |
| `tinylib_Msgp` | 66.33 | 2578.16 | 0 | 0 |

#### `DomainStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 299.00 | 571.83 | 80 | 7 |
| `itsmontoya_Typed` | 271.00 | 631.02 | 80 | 7 |
| `vmihailenco` | 515.80 | 331.51 | 80 | 7 |
| `shamaton` | 299.30 | 571.39 | 216 | 10 |
| `ugorji` | 363.60 | 470.26 | 80 | 7 |
| `tinylib_Msgp` | 118.40 | 1444.48 | 80 | 7 |

### Streaming

#### `StreamDomainStruct` Encode (opaque `io.Writer`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 180.70 | 946.52 | 0 | 0 |
| `itsmontoya_Typed` | 148.60 | 1150.64 | 0 | 0 |
| `vmihailenco` | 826.90 | 206.79 | 46 | 23 |
| `shamaton_v2` | 311.50 | 549.03 | 72 | 2 |
| `ugorji` | 255.50 | 669.15 | 0 | 0 |
| `tinylib_Msgp` | 108.10 | 1581.99 | 0 | 0 |

#### `StreamDomainStruct` Decode (opaque `io.Reader`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 422.10 | 405.13 | 80 | 7 |
| `itsmontoya_Typed` | 382.40 | 447.16 | 80 | 7 |
| `vmihailenco` | 548.60 | 311.70 | 80 | 7 |
| `shamaton_v2` | 700.10 | 244.26 | 328 | 26 |
| `ugorji` | 630.70 | 271.13 | 634 | 7 |
| `tinylib_Msgp` | 214.00 | 798.96 | 80 | 7 |

### Slices

#### `[]int64` (128 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 198.90 | 2901.20 | 24 | 1 |
| `vmihailenco` | 1939.00 | 297.56 | 24 | 1 |
| `shamaton` | 648.40 | 889.83 | 712 | 3 |
| `ugorji` | 614.00 | 939.71 | 24 | 1 |
| `tinylib_Msgp` | 276.20 | 2089.10 | 0 | 0 |

#### `[]int64` (128 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 399.90 | 1443.01 | 0 | 0 |
| `vmihailenco` | 3161.00 | 182.55 | 24 | 1 |
| `shamaton` | 553.30 | 1042.85 | 1080 | 3 |
| `ugorji` | 487.30 | 1184.19 | 0 | 0 |
| `tinylib_Msgp` | 258.00 | 2236.86 | 0 | 0 |

#### `[]string` (64 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 194.50 | 7583.95 | 24 | 1 |
| `vmihailenco` | 381.30 | 3868.82 | 24 | 1 |
| `shamaton` | 309.00 | 4773.77 | 1608 | 3 |
| `ugorji` | 370.40 | 3982.39 | 24 | 1 |
| `tinylib_Msgp` | 174.40 | 8459.42 | 0 | 0 |

#### `[]string` (64 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 695.40 | 2121.03 | 1536 | 64 |
| `vmihailenco` | 1125.00 | 1310.87 | 1536 | 64 |
| `shamaton` | 812.30 | 1815.85 | 2744 | 67 |
| `ugorji` | 900.80 | 1637.48 | 1536 | 64 |
| `tinylib_Msgp` | 579.30 | 2546.18 | 1536 | 64 |

### Maps

#### `map[string]int64` (32 entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 596.20 | 803.36 | 0 | 0 |
| `vmihailenco` | 2022.00 | 236.88 | 768 | 64 |
| `shamaton` | 668.70 | 716.29 | 528 | 2 |
| `ugorji` | 662.40 | 723.10 | 96 | 1 |
| `tinylib_Msgp` | 351.50 | 1362.61 | 0 | 0 |

#### `map[string]int64` (32 entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 752.20 | 636.76 | 512 | 32 |
| `vmihailenco` | 3157.00 | 151.75 | 1280 | 96 |
| `shamaton` | 920.20 | 520.52 | 2424 | 37 |
| `ugorji` | 1383.00 | 346.30 | 512 | 32 |
| `tinylib_Msgp` | 694.90 | 689.35 | 512 | 32 |

#### `map[string]any` (16 mixed entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 294.10 | 629.07 | 0 | 0 |
| `vmihailenco` | 345.80 | 535.04 | 0 | 0 |
| `shamaton` | 1380.00 | 134.01 | 2192 | 40 |
| `ugorji` | 267.80 | 690.92 | 0 | 0 |
| `tinylib_Msgp` | 213.20 | 867.84 | 0 | 0 |

#### `map[string]any` (16 mixed entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 750.40 | 246.53 | 272 | 29 |
| `vmihailenco` | 817.20 | 226.39 | 1480 | 33 |
| `shamaton` | 1548.00 | 119.55 | 784 | 62 |
| `ugorji` | 1619.00 | 114.29 | 320 | 36 |
| `tinylib_Msgp` | 513.90 | 360.01 | 272 | 29 |

## Reproduction

```bash
go test -count=1 -race ./...
go test -run=^$ -bench=. -benchmem -count=5 ./...
```

### Testing Against a Local Checkout

To benchmark against a sibling `../messagepack` checkout, temporarily add and then remove a `replace` directive:

```bash
go mod edit -replace=github.com/itsmontoya/messagepack=../messagepack
go mod edit -dropreplace=github.com/itsmontoya/messagepack
```
