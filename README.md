# Tax Calculator

A simple tax calculator written in Go. The project calculates tax-included prices for different tax rates.

## Description

The application reads prices from an input file (`prices.txt`) and calculates tax-included prices for different tax rates (0%, 7%, 10%, 15%). Results are saved to JSON files.

## Features

- Reading prices from a text file
- Calculating tax-included prices for multiple tax rates
- Saving results to JSON files
- Support for different I/O managers (filemanager, cmdmanager)
- Interface-based architecture

## Project Structure

```
tax-calculator/
├── main.go              # Main application file
├── prices/              # Tax calculation logic
├── filemanager/         # File operations manager
├── cmdmanager/          # Command line operations manager
├── iomanager/           # I/O interface
└── conversion/          # Conversion functions
```

## Usage

```bash
go run main.go
```

The application will automatically process prices for all tax rates and save results to `result_X.json` files.

## Note

**This project is part of the Go (Golang) learning process.** It was created for educational purposes to practice fundamental Go concepts such as:

- Structures and methods
- Interfaces
- Error handling
- File operations
- Code organization in packages
