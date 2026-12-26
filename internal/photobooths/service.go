package photobooths

import "sync"

type Service struct {
	mu        sync.Mutex
	nextID    int
	customers []Customer
}

func NewService() *Service {
	return &Service{
		nextID: 1,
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
