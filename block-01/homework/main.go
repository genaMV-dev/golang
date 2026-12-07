package main

import "fmt"

func main() {
	// Header
	fmt.Println("==============================")
	fmt.Println("      PRODUCT INFORMATION")
	fmt.Println("==============================")

	// Info
	fmt.Printf("Product ID: %d\n", 1001)
	fmt.Printf("Product name: %s\n", "Lenovo IdeaPad Slim 5")
	fmt.Printf("Category: %s\n", "Laptopts")
	fmt.Printf("Brend: %s\n\n", "Lenovo")

	// Price Details
	fmt.Println("------------- PRICE DETAILS -------------")
	fmt.Printf("Original price: %.2f$\n", 899.99)
	fmt.Printf("Discount: %d%%\n", 15)
	fmt.Printf("Final price: %.2f$\n", 764.99)

	// Availability
	fmt.Println("------------- AVAILABILITY -------------")
	fmt.Printf("In stock: %t\n", true)
	fmt.Printf("Quantity: %d\n", 12)
	fmt.Printf("Rating: %.1f/5\n", 4.8)

	// Specifications
	fmt.Println("\n-------------- SPECIFICATIONS ----------")
	fmt.Printf("Processor: %s\n", "AMD Ryzen 7")
	fmt.Printf("RAM: %d GB\n", 16)
	fmt.Printf("Storage: %d GB SSD\n", 512)
	fmt.Printf("Display: %.1f inches\n", 15.6)
	fmt.Printf("Warranty: %d months\n\n", 24)

	// Footer
	fmt.Println(`========================================`)
	fmt.Print("       Thank you for your visit!\n")
	fmt.Println("========================================")
}
