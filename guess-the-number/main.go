package main

import (
    "bufio"
    "fmt"
    "math/rand"
    "os"
    "strconv"
    "strings"
    "time"
)

func main() {
    rand.Seed(time.Now().UnixNano())
    reader := bufio.NewReader(os.Stdin)

    fmt.Println("Welcome to Guess-The-Number!")
    fmt.Print("Enter number of digits you want to play with (1-10): ")
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    n, err := strconv.Atoi(input)
    if err != nil || n < 1 || n > 10 {
        fmt.Println("Invalid number of digits. Exiting.")
        return
    }

    target := generateNumber(n)
    maxChances := n * n

    fmt.Printf("I've thought of a %d-digit number with no repeating digits.\n", n)
    fmt.Printf("You have %d chances to guess it.\n", maxChances)

    for chance := 1; chance <= maxChances; chance++ {
        fmt.Printf("\nChance %d/%d - Enter your guess: ", chance, maxChances)
        guessStr, _ := reader.ReadString('\n')
        guessStr = strings.TrimSpace(guessStr)

        if len(guessStr) != n || !isNumeric(guessStr) {
            fmt.Printf("Please enter exactly %d digits.\n", n)
            chance--
            continue
        }

        if hasRepeatingDigits(guessStr) {
            fmt.Println("Digits must not repeat. Try again.")
            chance--
            continue
        }

        correctDigits, correctPlaces := evaluateGuess(guessStr, target)

        if correctPlaces == n {
            fmt.Printf("Congratulations! You guessed the number %s correctly in %d chances!\n", target, chance)
            return
        }

        fmt.Printf("Correct digits: %d, Correct places: %d\n", correctDigits, correctPlaces)
    }

    fmt.Printf("Sorry, you've used all your chances. The number was %s\n", target)
}

// generateNumber creates a string of length n with non-repeating digits
func generateNumber(n int) string {
    digits := []rune("0123456789")
    rand.Shuffle(len(digits), func(i, j int) { digits[i], digits[j] = digits[j], digits[i] })
    return string(digits[:n])
}

func isNumeric(s string) bool {
    for _, r := range s {
        if r < '0' || r > '9' {
            return false
        }
    }
    return true
}

func hasRepeatingDigits(s string) bool {
    seen := make(map[rune]bool)
    for _, r := range s {
        if seen[r] {
            return true
        }
        seen[r] = true
    }
    return false
}

func evaluateGuess(guess, target string) (int, int) {
    correctDigits := 0
    correctPlaces := 0
    freq := make(map[rune]int)

    for _, r := range target {
        freq[r]++
    }

    for i, r := range guess {
        if freq[r] > 0 {
            correctDigits++
            freq[r]--
        }
        if target[i] == byte(r) {
            correctPlaces++
        }
    }
    return correctDigits, correctPlaces
}
