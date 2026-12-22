// Command registrykey makes the key that proves to the MCP registry that
// teit.dev belongs to us. Run it once: go run ./packaging/registrykey
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
)

func main() {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("TXT record for teit.dev (public):\nv=MCPv1; k=ed25519; p=%s\n\n", base64.StdEncoding.EncodeToString(public))
	fmt.Printf("GitHub secret MCP_PRIVATE_KEY (do not show it to anyone):\n%s\n", hex.EncodeToString(private.Seed()))
}
