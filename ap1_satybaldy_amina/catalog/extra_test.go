package catalog_test

import (
	"example.com/assignment1/catalog"
	"testing"
)

func TestSecondReturn(t *testing.T) {
	var c catalog.Catalog
	c.Add(42, "Dune")
	c.Borrow(42, 14)
	c.Return(42)
	if got := c.Return(42); got != "AVAILABLE" {
		t.Fatal(got)
	}
	b, _ := c.Lookup(42)
	if b.LoanDays != 0 {
		t.Fatal(b)
	}
}

func TestInvalidPeriodOnLoan(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	c.Borrow(7, 30)
	if got := c.Borrow(7, 31); got != "INVALID_DAYS" {
		t.Fatal(got)
	}
	b, _ := c.Lookup(7)
	if b.LoanDays != 30 {
		t.Fatal(b)
	}
}
