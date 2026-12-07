package main

import "fmt"

func main() {
    // Header
    fmt.Println("==============================")
    fmt.Println("      DEVELOPER PROFILE")
    fmt.Println("==============================")

    // Personal information
    fmt.Printf("Name: %s\n", "Alex")
    fmt.Printf("Profession: %s\n", "Fullstack Developer")
    fmt.Printf("Experience: %d years\n", 2)
    fmt.Printf("Expected salary: $%.2f\n", 1500.00)
    fmt.Printf("Available for work: %t\n", true)

    // Technologies
    fmt.Println("\nTechnologies:")
    fmt.Println("1. JavaScript")
    fmt.Println("2. React")
    fmt.Println("3. Next.js")
    fmt.Println("4. Vue.js")
    fmt.Println("5. Node.js")
    fmt.Println("6. Golang")

    // Footer
    fmt.Println("==============================")
    fmt.Printf("Learning progress: %d%%\n", 10)
    fmt.Println("==============================")
}