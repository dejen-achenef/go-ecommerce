//go:build !integration

package cart_test

import "github.com/bkielbasa/go-ecommerce/backend/cart/adapter"

func init() {
	storage = adapter.NewInMemory()
}

// Commit 35: Create order management system

// Commit 131: Create security audits
