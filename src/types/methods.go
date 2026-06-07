package types

func (s *StoreManager) GetNextStore() string {
	return s.Stores[s.Seed.Add(1) % int64(len(s.Stores))]
}
