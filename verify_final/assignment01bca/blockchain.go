package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

type Block struct {
	Index        int64
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
	Timestamp    time.Time
}

type Blockchain struct {
	Blocks []*Block
}

func NewBlockchain(genesisTransaction string, genesisNonce int) *Blockchain {
	bc := &Blockchain{
		Blocks: make([]*Block, 0),
	}
	genesisBlock := NewBlock(genesisTransaction, genesisNonce, "0")
	bc.Blocks = append(bc.Blocks, genesisBlock)
	return bc
}

func NewBlock(transaction string, nonce int, previousHash string) *Block {
	block := &Block{
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		Timestamp:    time.Now(),
	}
	return block
}

func (b *Block) SetIndex(index int64) {
	b.Index = index
}

// Hash = SHA256(transaction + nonce + previousHash + index + timestamp)
func (b *Block) CalculateHash() string {
	blockData := fmt.Sprintf("%s%d%s%d%s",
		b.Transaction,
		b.Nonce,
		b.PreviousHash,
		b.Index,
		b.Timestamp.String(),
	)
	hash := sha256.Sum256([]byte(blockData))
	return fmt.Sprintf("%x", hash)
}

func (bc *Blockchain) AddBlock(transaction string, nonce int) {
	previousBlock := bc.Blocks[len(bc.Blocks)-1]
	previousHash := previousBlock.Hash

	newBlock := NewBlock(transaction, nonce, previousHash)
	newBlock.SetIndex(int64(len(bc.Blocks)))
	newBlock.Hash = newBlock.CalculateHash()

	bc.Blocks = append(bc.Blocks, newBlock)
}

func (bc *Blockchain) ListBlocks() {
	fmt.Println("\n" + strings.Repeat("═", 80))
	fmt.Println("╔══════════════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                           BLOCKCHAIN - ALL BLOCKS                            ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════════════════════╝")
	fmt.Println(strings.Repeat("═", 80))

	for i, block := range bc.Blocks {
		fmt.Printf("\n┌─ BLOCK #%d %s┐\n", block.Index, strings.Repeat("─", 67-len(fmt.Sprintf("BLOCK #%d ", block.Index))))
		fmt.Println("│                                                                            │")
		fmt.Printf("│  Transaction: %-58s │\n", truncateString(block.Transaction, 58))
		fmt.Printf("│  Nonce: %-65d │\n", block.Nonce)
		fmt.Printf("│  Previous Hash: %-55s │\n", truncateString(block.PreviousHash, 55))
		fmt.Printf("│  Block Hash: %-59s │\n", truncateString(block.Hash, 59))
		fmt.Printf("│  Timestamp: %-61s │\n", block.Timestamp.Format("2006-01-02 15:04:05"))
		fmt.Println("│                                                                            │")

		if i < len(bc.Blocks)-1 {
			fmt.Println("└────────────────────────────────────────────────────────────────────────────┘")
		} else {
			fmt.Println("└─ END OF BLOCKCHAIN " + strings.Repeat("─", 53) + "┘")
		}
	}
	fmt.Println("\n" + strings.Repeat("═", 80))
}

// Helper function to truncate strings for better formatting
func truncateString(str string, maxLen int) string {
	if len(str) <= maxLen {
		return str
	}
	return str[:maxLen-3] + "..."
}

func (bc *Blockchain) ChangeBlock(blockIndex int, newTransaction string) {
	if blockIndex >= 0 && blockIndex < len(bc.Blocks) {
		bc.Blocks[blockIndex].Transaction = newTransaction
		fmt.Printf("Block #%d transaction changed to: %s\n", blockIndex, newTransaction)
	} else {
		fmt.Println("Invalid block index!")
	}
}

// Returns true if valid, false if tampered
func (bc *Blockchain) VerifyChain() bool {
	fmt.Println("\n" + strings.Repeat("═", 80))
	fmt.Println("╔══════════════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                         BLOCKCHAIN VERIFICATION                              ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════════════════════╝")
	fmt.Println(strings.Repeat("═", 80))

	isValid := true
	var tamperedBlocks []int

	for i, block := range bc.Blocks {
		recalculatedHash := block.CalculateHash()

		fmt.Printf("\n┌─ BLOCK #%d VERIFICATION %s┐\n", i, strings.Repeat("─", 55-len(fmt.Sprintf("BLOCK #%d VERIFICATION ", i))))
		fmt.Println("│                                                                            │")
		fmt.Printf("│  Stored Hash:       %-52s │\n", truncateString(block.Hash, 52))
		fmt.Printf("│  Recalculated Hash: %-52s │\n", truncateString(recalculatedHash, 52))

		if block.Hash != recalculatedHash {
			fmt.Printf("│    TAMPERED! Hash mismatch detected.                           │\n")
			isValid = false
			tamperedBlocks = append(tamperedBlocks, i)
		} else {
			fmt.Printf("│    Valid                                                         │\n")
		}

		// Check link to previous block (for non-genesis blocks)
		if i > 0 {
			if block.PreviousHash != bc.Blocks[i-1].Hash {
				fmt.Printf("│    TAMPERED! Previous hash link broken.                        │\n")
				isValid = false
				tamperedBlocks = append(tamperedBlocks, i)
			} else {
				fmt.Printf("│    Link to previous block valid                                 │\n")
			}
		}
		fmt.Println("│                                                                            │")
		fmt.Println("└────────────────────────────────────────────────────────────────────────────┘")
	}

	fmt.Println("\n" + strings.Repeat("═", 80))
	if isValid {
		fmt.Println("╔══════════════════════════════════════════════════════════════════════════════╗")
		fmt.Println("║                  BLOCKCHAIN IS VALID AND UNALTERED                           ║")
		fmt.Println("╚══════════════════════════════════════════════════════════════════════════════╝")
	} else {
		fmt.Println("╔══════════════════════════════════════════════════════════════════════════════╗")
		fmt.Printf("║          BLOCKCHAIN HAS BEEN TAMPERED WITH! Tampered block index: %v        ║\n", tamperedBlocks)
		fmt.Println("╚══════════════════════════════════════════════════════════════════════════════╝")
	}
	fmt.Println(strings.Repeat("═", 80) + "\n")

	return isValid
}
