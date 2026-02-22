# Guess-The-Number (Go)

A simple command-line game written in Go where the player tries to guess a randomly generated number.
The program asks for the number of digits to play with (between 1 and 10), generates a number with
that many non-repeating digits, and gives you a limited number of chances to guess it. After each
attempt the game returns feedback about how many digits are correct and how many of them are in
the correct position.

## 🎯 Features

- Configurable number of digits (1–10)
- Random number generated with no repeating digits
- Feedback after each guess:
  - **Correct digits**: how many digits in your guess appear anywhere in the target number.
  - **Correct places**: how many digits are in the right position.
- Maximum number of chances is `n * n`, where `n` is the chosen digit count.

## 🛠️ Requirements

- [Go 1.20+](https://golang.org/dl/) installed on your machine.

## 🚀 Building and Running

1. Open a terminal and navigate to the `guess-the-number` directory:
   ```bash
   cd /Users/vikas/Documents/Code/games/guess-the-number
   ```
2. (Optional) initialize the module if not already done:
   ```bash
   go mod init github.com/yourusername/games/guess-the-number
   ```
3. Fetch dependencies and tidy the module:
   ```bash
   go mod tidy
   ```
4. Build the binary:
   ```bash
   go build -o guess-the-number
   ```
5. Run the game:
   ```bash
   ./guess-the-number
   ```

Follow on-screen prompts to play. Enter your guesses as digits only; the game will remind you
if your input is invalid.

## 📝 Source Code Overview

The game logic is contained in `main.go` with helper functions:

- `generateNumber(n int) string` – generates a random non-repeating number.
- `isNumeric(s string) bool` – checks that the input contains only digits.
- `hasRepeatingDigits(s string) bool` – ensures guesses have unique digits.
- `evaluateGuess(guess, target string) (int, int)` – returns count of correct digits and
digits in correct places.

The main loop reads user input and handles validation, feedback, and victory/defeat conditions.

## 🧩 Contributing

Feel free to make improvements:

- Add more game modes or variants
- Improve input validation or user interface
- Port to other languages

Submit a pull request or open an issue with your ideas!

## 📄 License

This game is part of the **games** repository and inherits the [MIT License](../LICENSE).
Feel free to use, modify, and share.
