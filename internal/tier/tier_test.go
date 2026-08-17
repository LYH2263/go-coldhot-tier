package tier_test
import ("testing"; "github.com/LYH2263/go-coldhot-tier/internal/tier")
func TestMoveDownPreserves(t *testing.T) {
	s := tier.New()
	s.SetHot("k", "v")
	if err := s.MoveDown("k"); err != nil { t.Fatal(err) }
	if s.Get("k") != "v" { t.Fatal("lost") }
}
