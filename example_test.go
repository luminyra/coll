package coll_test

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/luminyra/coll"
)

func Example() {
	type order struct {
		id       int
		customer string
		cents    int
		paid     bool
	}
	orders := []order{
		{1, "alice", 1200, true},
		{2, "bob", 800, false},
		{3, "alice", 300, true},
		{4, "carol", 4500, true},
		{5, "bob", 2600, true},
	}
	paid := coll.From(orders).Filter(func(o order) bool { return o.paid })

	ids := paid.Map(func(o order) int { return o.id }).Collect()
	total := paid.Fold(0, func(sum int, o order) int { return sum + o.cents })
	customerName := func(o order) string { return o.customer }
	customers := paid.UniqBy(customerName).
		Map(customerName).
		Collect()

	fmt.Println("paid orders:", ids)
	fmt.Println("total (cents):", total)
	fmt.Println("customers:", customers)
	// Output:
	// paid orders: [1 3 4 5]
	// total (cents): 8600
	// customers: [alice carol bob]
}

func ExampleSeq() {
	type order struct {
		id   int
		paid bool
	}
	orders := []order{{1, true}, {2, false}, {3, true}, {4, true}}
	ids := coll.From(orders).
		Filter(func(o order) bool { return o.paid }).
		Map(func(o order) int { return o.id }).
		Take(2).Collect()
	fmt.Println(ids)
	// Output: [1 3]
}

func ExampleSeq_FlatMap() {
	shipments := coll.Of("SKU-101 SKU-102", "SKU-103 SKU-104")
	skus := shipments.FlatMap(strings.FieldsSeq)
	fmt.Println(skus.Count(), skus.Collect())
	// Output: 4 [SKU-101 SKU-102 SKU-103 SKU-104]
}

func ExampleSeq_Fold() {
	paidCents := coll.Of(1200, 300, 4500)
	total := paidCents.Fold(0, func(sum, cents int) int { return sum + cents })
	fmt.Println(total)
	// Output: 6000
}

func ExampleSeq_Indexed() {
	for i, customer := range coll.Of("alice", "bob").Indexed() {
		fmt.Println(i, customer)
	}
	// Output:
	// 0 alice
	// 1 bob
}

func ExampleFromSeq() {
	stock := map[string]int{"SKU-101": 12, "SKU-102": 0, "SKU-103": 5}
	inStock := coll.FromSeq(maps.Keys(stock)).Filter(func(sku string) bool { return stock[sku] > 0 })
	fmt.Println(slices.Sorted(inStock.Iter()))
	// Output: [SKU-101 SKU-103]
}

func ExampleGroupBy() {
	type order struct {
		id       int
		customer string
	}
	orders := []order{{1, "alice"}, {2, "bob"}, {3, "alice"}, {4, "carol"}, {5, "bob"}}
	byCustomer := coll.GroupBy(orders, func(o order) string { return o.customer })
	for _, customer := range slices.Sorted(maps.Keys(byCustomer)) {
		ids := coll.Map(byCustomer[customer], func(o order) int { return o.id })
		fmt.Println(customer, ids)
	}
	// Output:
	// alice [1 3]
	// bob [2 5]
	// carol [4]
}

func ExamplePartition() {
	type order struct {
		id   int
		paid bool
	}
	orders := []order{{1, true}, {2, false}, {3, true}, {4, true}, {5, true}}
	paid, pending := coll.Partition(orders, func(o order) bool { return o.paid })
	fmt.Printf("%d paid, %d pending\n", len(paid), len(pending))
	// Output: 4 paid, 1 pending
}

func ExampleSeq_Chunk() {
	type order struct {
		id   int
		paid bool
	}
	orders := []order{{1, true}, {2, false}, {3, true}, {4, true}}
	batches := coll.From(orders).
		Filter(func(o order) bool { return o.paid }).
		Map(func(o order) int { return o.id }).
		Chunk(2)
	for batch := range batches {
		fmt.Println("batch:", batch)
	}
	// Output:
	// batch: [1 3]
	// batch: [4]
}

func ExampleTryMap() {
	quantities, err := coll.TryMap([]string{"3", "1", "2"}, strconv.Atoi)
	fmt.Println(quantities, err)

	_, err = coll.TryMap([]string{"3", "one"}, func(s string) (int, error) {
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0, fmt.Errorf("quantity %q: %w", s, err)
		}
		return n, nil
	})
	fmt.Println(err)
	// Output:
	// [3 1 2] <nil>
	// quantity "one": strconv.Atoi: parsing "one": invalid syntax
}

func ExampleMapValues() {
	stock := map[string]int{"SKU-101": 12, "SKU-102": 0, "SKU-103": 5, "SKU-104": 0}
	inStock := maps.Clone(stock)
	maps.DeleteFunc(inStock, func(_ string, n int) bool { return n == 0 })

	labels := coll.MapValues(inStock, func(n int) string { return fmt.Sprintf("%d in stock", n) })
	for _, sku := range slices.Sorted(maps.Keys(labels)) {
		fmt.Println(sku, labels[sku])
	}
	// Output:
	// SKU-101 12 in stock
	// SKU-103 5 in stock
}

func Example_sets() {
	east := []string{"SKU-101", "SKU-102", "SKU-103", "SKU-102"}
	west := []string{"SKU-102", "SKU-104", "SKU-103"}
	fmt.Println("both:", coll.Intersect(east, west))
	fmt.Println("east only:", coll.Difference(east, west))
	fmt.Println("west only:", coll.Difference(west, east))
	fmt.Println("either:", coll.Union(east, west))
	// Output:
	// both: [SKU-102 SKU-103]
	// east only: [SKU-101]
	// west only: [SKU-104]
	// either: [SKU-101 SKU-102 SKU-103 SKU-104]
}
