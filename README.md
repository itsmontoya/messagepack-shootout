# messagepack-shootout

A fair, apples-to-apples Go MessagePack benchmark shootout comparing [`github.com/itsmontoya/messagepack`](https://github.com/itsmontoya/messagepack) `v0.8.0` against the major Go MessagePack libraries.

## Environment & Library Versions

- **Hardware:** Apple M3
- **OS/Arch:** `darwin/arm64`
- **Go:** `go1.27.3`

| Library | Version | Approach | `unsafe` | External Deps | Streaming (`io.Reader`/`io.Writer`) |
| --- | --- | --- | --- | --- | --- |
| `github.com/itsmontoya/messagepack` | `v0.8.0` | Zero-`unsafe` stdlib reflection + optional typed `Encodee`/`Decodee` hooks | No | None (stdlib only) | Yes (`Encoder`/`Decoder`, `Writer`/`Reader`, no read-ahead) |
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

All numbers below are **medians across 5 runs** (`-count=5`). Lower is better for `ns/op`, `B/op`, and `allocs/op`; higher is better for `MB/s`. The fastest implementation (`ns/op`) in each table is **bolded**.

### Highlights (`v0.8.0`)

- **Sub-50 ns reflection encode & `~175 ns` reflection decode:** On `v0.8.0`, `itsmontoya_Reflect` encodes `SmallStruct` in `49.10 ns/op` (`0 allocs/op`) and decodes `DomainStruct` in `174.90 ns/op` (`80 B/op` / `3 allocs/op` vs. `204.20 ns/op` / `7 allocs/op` for `itsmontoya_Typed`), while `StreamDomainStruct` Decode runs in `277.70 ns/op` (`80 B/op` / `3 allocs/op` vs. `319.40 ns/op` / `7 allocs/op`).
- **Leads all slice & map workloads + streaming encode:** Pure-stdlib, zero-`unsafe` `itsmontoya/messagepack` `v0.8.0` posts the fastest 5-run median across all 8 slice and map encode/decode benchmarks (`[]int64`, `[]string`, `map[string]int64`, `map[string]any`) and leads `StreamDomainStruct` Encode (`itsmontoya_Typed` at `92.60 ns/op`, `itsmontoya_Reflect` at `98.91 ns/op` vs. `tinylib_Msgp` at `108.20 ns/op`).
- **1-alloc string-slab decoding:** Batched string-slab allocation keeps `[]string` Decode at `1408 B/op` / `1 alloc/op` (`458.60 ns/op`) and `map[string]int64` Decode at `288 B/op` / `1 alloc/op` (`592.20 ns/op`), versus `64` and `32` allocs/op respectively for `vmihailenco`, `ugorji`, and `tinylib_Msgp`, while `map[string]any` Decode runs in `425.40 ns/op` with `232 B/op` / `10 allocs/op`.

### Structs

#### `SmallStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 49.10 | 1812.50 | 0 | 0 |
| `itsmontoya_Typed` | 45.98 | 1935.76 | 0 | 0 |
| `vmihailenco` | 137.40 | 647.67 | 0 | 0 |
| `shamaton` | 141.90 | 627.42 | 144 | 2 |
| `ugorji` | 91.57 | 971.92 | 0 | 0 |
| **`tinylib_Msgp`** | **31.47** | 2828.54 | 0 | 0 |

#### `SmallStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 83.14 | 1070.55 | 40 | 2 |
| `itsmontoya_Typed` | 94.94 | 937.40 | 40 | 2 |
| `vmihailenco` | 261.20 | 340.70 | 40 | 2 |
| `shamaton` | 128.30 | 693.83 | 72 | 3 |
| `ugorji` | 174.80 | 509.19 | 40 | 2 |
| **`tinylib_Msgp`** | **46.08** | 1931.37 | 40 | 2 |

#### `DomainStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 94.12 | 1816.92 | 0 | 0 |
| `itsmontoya_Typed` | 90.68 | 1885.66 | 0 | 0 |
| `vmihailenco` | 286.90 | 595.95 | 24 | 1 |
| `shamaton` | 293.80 | 582.03 | 272 | 4 |
| `ugorji` | 169.80 | 1007.13 | 0 | 0 |
| **`tinylib_Msgp`** | **66.54** | 2570.03 | 0 | 0 |

#### `DomainStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 174.90 | 977.70 | 80 | 3 |
| `itsmontoya_Typed` | 204.20 | 837.32 | 80 | 7 |
| `vmihailenco` | 520.80 | 328.32 | 80 | 7 |
| `shamaton` | 295.10 | 579.42 | 216 | 10 |
| `ugorji` | 356.50 | 479.60 | 80 | 7 |
| **`tinylib_Msgp`** | **118.50** | 1443.53 | 80 | 7 |

### Streaming

#### `StreamDomainStruct` Encode (opaque `io.Writer`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 98.91 | 1728.77 | 0 | 0 |
| **`itsmontoya_Typed`** | **92.60** | 1846.72 | 0 | 0 |
| `vmihailenco` | 815.90 | 209.60 | 46 | 23 |
| `shamaton_v2` | 281.60 | 607.24 | 72 | 2 |
| `ugorji` | 251.80 | 679.14 | 0 | 0 |
| `tinylib_Msgp` | 108.20 | 1579.84 | 0 | 0 |

#### `StreamDomainStruct` Decode (opaque `io.Reader`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 277.70 | 615.70 | 80 | 3 |
| `itsmontoya_Typed` | 319.40 | 535.35 | 80 | 7 |
| `vmihailenco` | 550.30 | 310.72 | 80 | 7 |
| `shamaton_v2` | 695.10 | 246.02 | 328 | 26 |
| `ugorji` | 630.80 | 271.07 | 638 | 7 |
| **`tinylib_Msgp`** | **212.30** | 805.61 | 80 | 7 |

### Slices

#### `[]int64` (128 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **198.90** | 2900.84 | 24 | 1 |
| `vmihailenco` | 1914.00 | 301.53 | 24 | 1 |
| `shamaton` | 643.80 | 896.18 | 712 | 3 |
| `ugorji` | 613.50 | 940.45 | 24 | 1 |
| `tinylib_Msgp` | 275.30 | 2095.65 | 0 | 0 |

#### `[]int64` (128 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **223.70** | 2579.90 | 0 | 0 |
| `vmihailenco` | 3168.00 | 182.13 | 24 | 1 |
| `shamaton` | 552.50 | 1044.26 | 1080 | 3 |
| `ugorji` | 486.90 | 1184.99 | 0 | 0 |
| `tinylib_Msgp` | 257.60 | 2240.34 | 0 | 0 |

#### `[]string` (64 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **153.10** | 9631.22 | 24 | 1 |
| `vmihailenco` | 381.30 | 3868.05 | 24 | 1 |
| `shamaton` | 317.50 | 4645.37 | 1608 | 3 |
| `ugorji` | 370.50 | 3980.96 | 24 | 1 |
| `tinylib_Msgp` | 173.30 | 8508.87 | 0 | 0 |

#### `[]string` (64 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **458.60** | 3216.13 | 1408 | 1 |
| `vmihailenco` | 1140.00 | 1294.40 | 1536 | 64 |
| `shamaton` | 814.60 | 1810.72 | 2744 | 67 |
| `ugorji` | 901.80 | 1635.58 | 1536 | 64 |
| `tinylib_Msgp` | 578.50 | 2549.75 | 1536 | 64 |

### Maps

#### `map[string]int64` (32 entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **322.70** | 1484.57 | 0 | 0 |
| `vmihailenco` | 1951.00 | 245.45 | 768 | 64 |
| `shamaton` | 655.30 | 730.94 | 528 | 2 |
| `ugorji` | 639.20 | 749.33 | 96 | 1 |
| `tinylib_Msgp` | 338.80 | 1413.61 | 0 | 0 |

#### `map[string]int64` (32 entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **592.20** | 808.85 | 288 | 1 |
| `vmihailenco` | 3219.00 | 148.82 | 1280 | 96 |
| `shamaton` | 926.40 | 517.05 | 2424 | 37 |
| `ugorji` | 1387.00 | 345.31 | 512 | 32 |
| `tinylib_Msgp` | 707.80 | 676.71 | 512 | 32 |

#### `map[string]any` (16 mixed entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **206.70** | 895.14 | 0 | 0 |
| `vmihailenco` | 361.00 | 512.44 | 0 | 0 |
| `shamaton` | 1428.00 | 129.57 | 2192 | 40 |
| `ugorji` | 277.80 | 666.02 | 0 | 0 |
| `tinylib_Msgp` | 229.70 | 805.32 | 0 | 0 |

#### `map[string]any` (16 mixed entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| **`itsmontoya`** | **425.40** | 434.88 | 232 | 10 |
| `vmihailenco` | 816.80 | 226.48 | 1480 | 33 |
| `shamaton` | 1558.00 | 118.77 | 784 | 62 |
| `ugorji` | 1605.00 | 115.28 | 320 | 36 |
| `tinylib_Msgp` | 502.30 | 368.27 | 272 | 29 |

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
