package photobooths

import "sync"

type Service struct {
	mu        sync.Mutex
	nextID    int
	customers []Customer
}

func NewService() *Service {
	return &Service{
		nextID:    1,
		customers: []Customer{},
	}
}

func (s *Service) CreateCustomer(c Customer) Customer {
	s.mu.Lock()
	defer s.mu.Unlock()

	c.ID = s.nextID
	s.nextID++
	s.customers = append(s.customers, c)
	return c
}

func (s *Service) GetCustomers() []Customer {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Customer, len(s.customers))
	copy(result, s.customers)
	return result
}

func (s *Service) UpdateCustomer(id int, c Customer) (Customer, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.customers {
		if existing.ID == id {
			c.ID = id
			s.customers[i] = c
			return c, true
		}
	}
	return Customer{}, false
}

func (s *Service) DeleteCustomer(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.customers {
		if existing.ID == id {
			s.customers = append(s.customers[:i], s.customers[i+1:]...)
			return true
		}
	}
	return false
}
