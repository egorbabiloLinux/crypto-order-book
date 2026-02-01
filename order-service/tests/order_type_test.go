package tests

import (
	"order-service/internal/domain/models/order"
	"testing"
)

func TestIsValid_HappyPath(t *testing.T) {
	var sideType order.SideType = "bid"

	if !sideType.IsValid() {
		t.Errorf("expected = %t, valid = %t", true, sideType.IsValid())
	}
}