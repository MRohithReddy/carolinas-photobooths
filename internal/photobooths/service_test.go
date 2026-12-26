package photobooths

import (
	"sync"
	"testing"
)

func TestGetCustomers_InitialEmptySlice(t *testing.T) {
	svc := NewService()

	got := svc.GetCustomers()
	if got == nil {
		t.Fatal("expected non-nil empty slice, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("expected 0 customers, got %d", len(got))
	}
}

func TestCreateCustomer_AssignsSequentialIDs(t *testing.T) {
	svc := NewService()

	inputs := []Customer{
		{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"},
		{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"},
		{Name: "Carol", Email: "carol@example.com", Phone: "555-0103"},
	}

	for i, in := range inputs {
		got := svc.CreateCustomer(in)
		wantID := i + 1
		if got.ID != wantID {
			t.Errorf("customer %d: expected ID %d, got %d", i, wantID, got.ID)
		}
		if got.Name != in.Name || got.Email != in.Email || got.Phone != in.Phone {
			t.Errorf("customer %d: expected fields %+v, got %+v", i, in, got)
		}
	}

	all := svc.GetCustomers()
	if len(all) != len(inputs) {
		t.Fatalf("expected %d customers, got %d", len(inputs), len(all))
	}
	for i, c := range all {
		if c.ID != i+1 || c.Name != inputs[i].Name {
			t.Errorf("stored customer %d: expected ID %d and Name %q, got %+v", i, i+1, inputs[i].Name, c)
		}
	}
}

func TestCreateCustomer_OverwritesClientSuppliedID(t *testing.T) {
	svc := NewService()

	first := svc.CreateCustomer(Customer{
		ID:    99,
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "555-0101",
	})
	if first.ID != 1 {
		t.Fatalf("expected ID 1, got %d", first.ID)
	}

	second := svc.CreateCustomer(Customer{
		ID:    500,
		Name:  "Bob",
		Email: "bob@example.com",
		Phone: "555-0102",
	})
	if second.ID != 2 {
		t.Fatalf("expected ID 2, got %d", second.ID)
	}
}

func TestGetCustomers_ReturnsDefensiveCopy(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "555-0101",
	})

	snapshot := svc.GetCustomers()
	snapshot[0].Name = "Mutated"

	fresh := svc.GetCustomers()
	if fresh[0].Name != "Alice" {
		t.Fatalf("expected internal state to remain %q, got %q", "Alice", fresh[0].Name)
	}
}

func TestService_Concurrency(t *testing.T) {
	svc := NewService()
	const goroutines = 50

	var wg sync.WaitGroup
	wg.Add(goroutines * 2)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			svc.CreateCustomer(Customer{
				Name:  "User",
				Email: "user@example.com",
				Phone: "555-0199",
			})
		}()
		go func() {
			defer wg.Done()
			_ = svc.GetCustomers()
		}()
	}

	wg.Wait()

	all := svc.GetCustomers()
	if len(all) != goroutines {
		t.Fatalf("expected %d customers, got %d", goroutines, len(all))
	}

	seen := make(map[int]bool, goroutines)
	for _, c := range all {
		if seen[c.ID] {
			t.Fatalf("duplicate ID found: %d", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestUpdateCustomer_Existing(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})
	svc.CreateCustomer(Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"})

	got, ok := svc.UpdateCustomer(2, Customer{
		ID:    999,
		Name:  "Robert",
		Email: "robert@example.com",
		Phone: "555-9999",
	})
	if !ok {
		t.Fatal("expected update to succeed")
	}
	if got.ID != 2 || got.Name != "Robert" || got.Email != "robert@example.com" || got.Phone != "555-9999" {
		t.Fatalf("unexpected updated customer: %+v", got)
	}

	all := svc.GetCustomers()
	if len(all) != 2 {
		t.Fatalf("expected 2 customers, got %d", len(all))
	}
	if all[0].Name != "Alice" {
		t.Errorf("expected first customer unchanged, got %+v", all[0])
	}
	if all[1] != got {
		t.Errorf("expected stored customer %+v, got %+v", got, all[1])
	}
}

func TestUpdateCustomer_NotFound(t *testing.T) {
	svc := NewService()

	got, ok := svc.UpdateCustomer(1, Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})
	if ok {
		t.Fatalf("expected update to fail for missing ID, got %+v", got)
	}
	if got != (Customer{}) {
		t.Fatalf("expected zero Customer, got %+v", got)
	}
}

func TestDeleteCustomer_ExistingAndPreservesOrder(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})
	svc.CreateCustomer(Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"})
	svc.CreateCustomer(Customer{Name: "Carol", Email: "carol@example.com", Phone: "555-0103"})

	if !svc.DeleteCustomer(2) {
		t.Fatal("expected delete to return true")
	}

	all := svc.GetCustomers()
	if len(all) != 2 {
		t.Fatalf("expected 2 customers after delete, got %d", len(all))
	}
	if all[0].ID != 1 || all[1].ID != 3 {
		t.Fatalf("expected remaining IDs [1, 3], got [%d, %d]", all[0].ID, all[1].ID)
	}

	// Verify next created customer does not reuse deleted ID.
	created := svc.CreateCustomer(Customer{Name: "Dan", Email: "dan@example.com", Phone: "555-0104"})
	if created.ID != 4 {
		t.Fatalf("expected ID 4, got %d", created.ID)
	}
}

func TestDeleteCustomer_NotFound(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})

	if svc.DeleteCustomer(99) {
		t.Fatal("expected delete to return false for missing ID")
	}
	if len(svc.GetCustomers()) != 1 {
		t.Fatal("expected existing customer to remain")
	}
}

func TestService_ConcurrencyUpdateAndDelete(t *testing.T) {
	svc := NewService()
	const count = 30
	for i := 0; i < count; i++ {
		svc.CreateCustomer(Customer{Name: "Init", Email: "init@example.com", Phone: "555-0000"})
	}

	var wg sync.WaitGroup
	wg.Add(count * 2)
	for i := 1; i <= count; i++ {
		id := i
		go func() {
			defer wg.Done()
			svc.UpdateCustomer(id, Customer{Name: "Updated", Email: "u@example.com", Phone: "555-1111"})
		}()
		go func() {
			defer wg.Done()
			svc.DeleteCustomer(id)
		}()
	}
	wg.Wait()

	if got := len(svc.GetCustomers()); got != 0 {
		t.Fatalf("expected 0 remaining customers, got %d", got)
	}
}
