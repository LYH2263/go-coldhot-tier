package tier
type Store struct { hot, cold map[string]string }
func New() *Store { return &Store{hot: map[string]string{}, cold: map[string]string{}} }
func (s *Store) SetHot(key, val string) { s.hot[key] = val }
func (s *Store) MoveDown(key string) error {
	v, ok := s.hot[key]
	if !ok { return nil }
	s.cold[key] = v
	delete(s.hot, key)
	return nil
}
func (s *Store) Get(key string) string {
	if v, ok := s.hot[key]; ok { return v }
	return s.cold[key]
}
