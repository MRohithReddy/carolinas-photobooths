package photobooths

import (
	"errors"
	"strings"
	"sync"
)

var (
	ErrNotFound       = errors.New("customer not found")
	ErrDuplicateEmail = errors.New("email already exists")
	ErrDuplicatePhone = errors.New("phone number already exists")
)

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

func (s *Service) CreateCustomer(c Customer) (Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := checkDuplicate(s.customers, 0, c); err != nil {
		return Customer{}, err
	}

	c.ID = s.nextID
	s.nextID++
	s.customers = append(s.customers, c)
	return c, nil
}

func (s *Service) GetCustomers() []Customer {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Customer, len(s.customers))
	copy(result, s.customers)
	return result
}

func (s *Service) UpdateCustomer(id int, c Customer) (Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i, existing := range s.customers {
		if existing.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return Customer{}, ErrNotFound
	}

	if err := checkDuplicate(s.customers, id, c); err != nil {
		return Customer{}, err
	}

	c.ID = id
	s.customers[idx] = c
	return c, nil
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

func checkDuplicate(customers []Customer, excludeID int, c Customer) error {
	for _, existing := range customers {
		if existing.ID == excludeID {
			continue
		}
		if strings.EqualFold(existing.Email, c.Email) {
			return ErrDuplicateEmail
		}
		if existing.Phone == c.Phone {
			return ErrDuplicatePhone
		}
	}
	return nil
}
