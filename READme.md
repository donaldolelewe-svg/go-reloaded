# Text Processor

A simple Go-based text processing tool that reads a text file, applies a series of transformations, and writes the processed result to an output file.

The program supports:
- Hexadecimal number conversion
- Binary number conversion
- Word case transformations
- Punctuation formatting
- Quote formatting
- Article correction (`a` → `an`)

---

## Features

### 1. Hexadecimal Conversion

Converts hexadecimal values followed by `(hex)` into decimal numbers.

### Example

Input:
The value is 2A (hex)


Output:
The value is 42
---

### 2. Binary Conversion

Converts binary values followed by `(bin)` into decimal numbers.

### Example

Input:
There are 1010 (bin) items

Output:
There are 10 items
---
### 3. Case Commands
Supports text transformation commands:

| Command | Description |
|--------|-------------|
| `(up)` | Converts previous word to uppercase |
| `(low)` | Converts previous word to lowercase |
| `(cap)` | Capitalizes previous word |

You can also specify the number of words to modify.
### Examples
Input:
hello world (up)

Output:
hello WORLD
---

### 4. Punctuation Formatting
Fixes spacing around punctuation marks.
### Example
Input:
Hello ,world !
Output:
Hello, world!
Supported punctuation:
. , ! ? : ;
---

### 5. Quote Formatting
Normalizes spacing inside single quotes.
### Example
Input:
' hello world '
Output:
'hello world'

### 6. Article Correction
Automatically changes: a
to: an
before words starting with: a, e, i, o, u, h
### Example

Input:
This is a apple
Output:
This is an apple
---
Input and Output

The program reads from: sample.txt
and writes the processed text to: result.txt

Example:
sample.txt
      |
      v
Text Processor
      |
      v
result.txt
Project Structure
.
├── main.go
├── sample.txt
├── result.txt
└── README.md
