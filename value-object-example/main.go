package main

import "fmt"

func main() {
	price, _ := NewMoney(1999, "usd")
	tax, _ := NewMoney(160, "usd")
	total, _ := price.Add(tax)
	fmt.Printf("price=%d %s  tax=%d %s  total=%d %s\n",
		price.Amount(), price.Currency(),
		tax.Amount(), tax.Currency(),
		total.Amount(), total.Currency())

	email, err := NewEmail("Alice@Example.com")
	if err != nil {
		fmt.Println("invalid email:", err)
		return
	}
	fmt.Println("email:", email)

	_, err = NewEmail("bad-email")
	fmt.Println("bad email error:", err)
}
