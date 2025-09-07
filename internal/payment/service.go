package payment

import "fmt"

// Função exemplo de processamento de pagamento
func ProcessPayment(amount float64, card string) error {
    fmt.Printf("Processando pagamento de R$%.2f no cartão %s\n", amount, card)
    return nil
}
