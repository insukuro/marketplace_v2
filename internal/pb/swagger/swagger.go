package swagger

import _ "embed"

//go:embed inventory/inventory.swagger.json
var Inventory []byte

//go:embed orders/orders.swagger.json
var Orders []byte
