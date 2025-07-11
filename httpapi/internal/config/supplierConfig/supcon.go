package supplierconfig

import "time"

type SupplierServiceConfig struct {
    ServerHost       string        `envconfig:"SUPPLIER_SERVER_HOST" default:"supplier"`
    ServerPort       string        `envconfig:"SUPPLIER_SERVER_PORT" default:"9542"`
    ServerType       string        `envconfig:"SUPPLIER_SERVER_TYPE" default:"rpc"`
    HttpReadTimeout  time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
    HttpWriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
    HttpIdleTimeout  time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"1000s"`
}
