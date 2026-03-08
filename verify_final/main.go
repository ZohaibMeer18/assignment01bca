package main

import (
	"blockchainassignment/assignment01bca"
	"fmt"
)

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║         BLOCKCHAIN ASSIGNMENT - ROLL NUMBER: 1745                  ║")
	fmt.Println("║                        Tamper Detection                            ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════════╝")

	//Transaction = 'Genesis Block - 1745'
	// and Nonce = Sum of digits of 1745 (1+7+4+5 = 17)
	blockchain := assignment01bca.NewBlockchain("Genesis Block - 1745", 17)
	blockchain.Blocks[0].Hash = blockchain.Blocks[0].CalculateHash()

	fmt.Println("\n[1] Creating 3 blocks...")

	blockchain.AddBlock("Alice to Bob - 745 coins transferred", 42)

	blockchain.AddBlock("Bob to Charlie - 100 coins", 88)

	fmt.Println("\n[2] Printing blockchain before tampering...")
	blockchain.ListBlocks()

	fmt.Println("\n[3] Verifying blockchain integrity (before tampering)...")
	validBefore := blockchain.VerifyChain()

	fmt.Println("\n[4] TAMPERING WITH BLOCK #1...")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	blockchain.ChangeBlock(1, "Alice to Bob - 1000 coins transferred (TAMPERED!)")

	fmt.Println("\n[5] Printing blockchain after tampering...")
	blockchain.ListBlocks()

	fmt.Println("\n[6] Verifying blockchain integrity (after tampering)...")
	validAfter := blockchain.VerifyChain()

	fmt.Println("\n" + "╔════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                              SUMMARY                               ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════════╝")
	fmt.Printf("Blockchain valid BEFORE tampering: %v\n", validBefore)
	fmt.Printf("Blockchain valid AFTER tampering:  %v\n", validAfter)
}
