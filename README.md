# Test Komerce - Coding Challenge Solutions

This project contains solutions to two coding problems implemented in Go.

## Problems

### 1. Sort Characters (SCS) - 50 Points

**Problem Description:**
Separate and display vowel and consonant characters from input text based on specific rules.

**Rules:**

- Preserve the original order of appearance
- Separate vowels and consonants
- Treat all characters as lowercase
- Ignore whitespaces

**Example:**

```
Input one line of words: Sample Case
Vowel Characters: aeae
Consonant Characters: smplcs
```

### 2. PSBB (Pembatasan Sosial Berskala Besar) - 60 Points

**Problem Description:**
Calculate the minimum number of minibuses required to transport families to a wedding during COVID-19 pandemic restrictions.

**Constraints:**

- Each minibus can carry a maximum of 4 passengers
- Each family must ride in the same bus
- One bus can carry members of at most two families

**Example:**

```
Input the number of families: 5
Input the number of members in the family (separated by a space): 1 2 4 3 3
Minimum bus required is: 4
```

## Project Structure

```
.
├── cmd/
│   ├── scs/
│   │   ├── main.go          # Sort Characters solution
│   │   └── main_test.go     # Unit tests for SCS
│   └── psbb/
│       ├── main.go          # PSBB solution
│       └── main_test.go     # Unit tests for PSBB
├── internal/
│   └── prompt/
│       └── ask.go           # Helper for user input
├── Makefile                 # Build and run commands
└── README.md
```

## Prerequisites

- Go 1.16 or higher
- (Optional) `gotestdox` for better test output formatting

## Installation

1. Clone the repository:

```bash
git clone git@github.com:ucok-man/technical-test-komerce.git
cd technical-test-komerce
```

2. Install dependencies:

```bash
go mod download
```

3. (Optional) Install gotestdox for enhanced test output:

```bash
go install github.com/bitfield/gotestdox/cmd/gotestdox@latest
```

## Usage

### Running the Programs

**Sort Characters (SCS):**

```bash
make run/scs
```

**PSBB (Minibus Calculator):**

```bash
make run/psbb
```

**Direct execution:**

```bash
go run ./cmd/scs
go run ./cmd/psbb
```

### Running Tests

**Run all tests with coverage:**

```bash
make test
```

**Run tests with gotestdox (enhanced output):**

```bash
make test/doc
```

**Run specific package tests:**

```bash
go test ./cmd/scs -v
go test ./cmd/psbb -v
```

### Available Make Commands

```bash
make help          # Display all available commands
make run/scs       # Run Sort Characters solution
make run/psbb      # Run PSBB solution
make test          # Run all tests with coverage
make test/doc      # Run tests with gotestdox formatting
```

## Algorithm Explanation

### Sort Characters (SCS)

The solution iterates through each character in the input string:

1. Skips whitespace characters
2. Converts characters to lowercase
3. Checks if the character is a letter
4. Separates vowels (a, e, i, o, u) and consonants
5. Preserves the original order of appearance

**Time Complexity:** O(n) where n is the length of the input string

### PSBB (Minibus Allocation)

The solution uses a two-pointer greedy algorithm:

1. Sorts families by member count in ascending order
2. Uses two pointers (left for smallest, right for largest families)
3. Attempts to pair the smallest and largest families that fit in one bus (≤4 passengers)
4. If they don't fit together, assigns the larger family to a separate bus
5. Counts the minimum buses required

**Time Complexity:** O(n log n) due to sorting, where n is the number of families
