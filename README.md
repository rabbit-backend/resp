# RESP Parser (Go)

![Go Version](https://img.shields.io/badge/go-1.20+-blue)
![License](https://img.shields.io/badge/license-MIT-green)
![Status](https://img.shields.io/badge/status-experimental-orange)

A streaming RESP (REdis Serialization Protocol) parser implemented in Go using finite state machines (FSM).

---

# 🚀 Features

- ✅ Streaming-safe parsing (`bufio.Reader`)
- ✅ FSM-based design per RESP type
- ✅ Recursive array support
- ✅ Strict protocol validation
- ✅ Modular and extensible

---

# 📦 Supported RESP Types

| Type          | Prefix | Description               |
| ------------- | ------ | ------------------------- |
| Simple String | `+`    | Short text                |
| Error         | `-`    | Error message             |
| Integer       | `:`    | Signed integer            |
| Bulk String   | `$`    | Length-prefixed string    |
| Array         | `*`    | Collection of RESP values |

---

# 🧠 Architecture

```text
Connection → Reader → Dispatcher → Type Parser → RespValue
```

- Each type has its own FSM
- Arrays recursively invoke parsers
- Parsing is incremental (stream-friendly)

---

# 🟢 Simple String FSM

```mermaid
stateDiagram-v2
    [*] --> Q0
    Q0 --> Q1 : '+'
    Q0 --> ERR
    Q1 --> Q1 : collect
    Q1 --> Q2 : '\r'
    Q1 --> ERR
    Q2 --> Q3 : '\n'
    Q2 --> ERR
    Q3 --> [*]
```

---

# 🔵 Integer FSM

```mermaid
stateDiagram-v2
    [*] --> Q0
    Q0 --> Q1 : ':'
    Q1 --> Q2 : sign
    Q1 --> Q4 : digit
    Q2 --> Q4 : digit
    Q4 --> Q4 : digit
    Q4 --> Q5 : '\r'
    Q5 --> Q6 : '\n'
    Q6 --> [*]
```

---

# 🟣 Bulk String FSM

```mermaid
stateDiagram-v2
    [*] --> Q0
    Q0 --> Q1 : '$'
    Q1 --> Q1 : digit
    Q1 --> Q2 : '\r'
    Q1 --> NULL
    Q2 --> Q3 : '\n'
    Q3 --> Q3 : read data
    Q3 --> Q4 : '\r'
    Q4 --> Q5 : '\n'
    Q5 --> [*]
```

---

# 🟡 Array FSM

```mermaid
stateDiagram-v2
    [*] --> Q0
    Q0 --> Q1 : '*'
    Q1 --> Q2 : len
    Q1 --> NULL
    Q2 --> Q3 : '\r'
    Q3 --> Q4 : '\n'
    Q4 --> ELEM : len > 0
    Q4 --> DONE : len == 0
    ELEM --> ELEM : parse element
    ELEM --> DONE : len == 0
    DONE --> [*]
```

---

# 🔁 Example

## Input

```
*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n
```

## Parsing Flow

1. Read array of length 2
2. Parse bulk string "GET"
3. Parse bulk string "key"

---

# 🧪 Usage Example

```go
reader := bufio.NewReader(conn)
parser := arrays.NewArrayParser()

resp, err := parser.Parse(reader)
if err != nil {
    log.Fatal(err)
}

fmt.Println(resp.Value())
```

---

# 📡 Streaming Behavior

Handles:

### Partial reads

```
$5\r\nhe
llo\r\n
```

### Multiple messages

```
+OK\r\n+PONG\r\n
```

---

# ⚠️ Error Handling

- Invalid structure → error
- Invalid CRLF → error
- Length mismatch → error
- Unexpected EOF → error

👉 Connection should be closed on error

---

# 🛡️ Safety Considerations

- Add max bulk length (e.g. 512MB)
- Add max array size
- Protect against overflow
- Handle timeouts

---

# 🧪 Testing

Includes:

- ✅ Valid cases
- ✅ Nested arrays
- ✅ Mixed types
- ❌ Invalid inputs
- ❌ Partial payloads

---

# 🛠️ Future Improvements

- Central dispatcher parser
- RESP3 support
- Pipeline support
- Fuzz testing
- Performance optimizations

---

# 📄 License

MIT License

---

# 🙌 Acknowledgements

Inspired by Redis protocol design and FSM-based parsing techniques.
