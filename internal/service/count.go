package service

import (
	"dhkr/internal/api/dto"
	"fmt"
	"sync/atomic"
)

var (
	count1 atomic.Int64
	count2 atomic.Int64
	count3 atomic.Int64
	count4 atomic.Int64
	count5 atomic.Int64
	count6 atomic.Int64
	count7 atomic.Int64
)

type CountService interface {
	GetCount(id int) (dto.Count, error)
	PutCount(id int) (dto.Count, error)
}

type countService struct {
}

func NewCountService() CountService {
	return &countService{}
}

func (s *countService) GetCount(id int) (dto.Count, error) {
	var amount int64

	switch id {
	case 1:
		amount = count1.Load()
	case 2:
		amount = count2.Load()
	case 3:
		amount = count3.Load()
	case 4:
		amount = count4.Load()
	case 5:
		amount = count5.Load()
	case 6:
		amount = count6.Load()
	case 7:
		amount = count7.Load()
	default:
		return dto.Count{}, fmt.Errorf("invalid count ID: %d", id)
	}

	return dto.Count{ID: id, Amount: amount}, nil
}

func (s *countService) PutCount(id int) (dto.Count, error) {
	var amount int64

	switch id {
	case 1:
		amount = count1.Add(1)
	case 2:
		amount = count2.Add(1)
	case 3:
		amount = count3.Add(1)
	case 4:
		amount = count4.Add(1)
	case 5:
		amount = count5.Add(1)
	case 6:
		amount = count6.Add(1)
	case 7:
		amount = count7.Add(1)
	default:
		return dto.Count{}, fmt.Errorf("invalid count ID: %d", id)
	}

	return dto.Count{ID: id, Amount: amount}, nil
}
