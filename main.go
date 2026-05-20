package main

import (
    "bufio"
    "fmt"
    "os"
    "os/exec"
    "strings"
)

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    fmt.Print("> 🥒 ")

    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.Fields(line)
        if len(parts) == 0 {
            fmt.Print("> 🥒 ")
            continue
        }
        cmd := parts[0]
        args := parts[1:]

        switch cmd {
        case "exit":
            return
        case "rotate":
            fmt.Println("Огурец крутится (анимация)")
        default:
            // Выполняем реальную системную команду
            execCmd := exec.Command(cmd, args...)
            execCmd.Stdout = os.Stdout
            execCmd.Stderr = os.Stderr
            err := execCmd.Run()
            if err != nil {
                fmt.Println("Ошибка:", err)
            }
        }
			fmt.Print("> 🥒 ")
    }
}
