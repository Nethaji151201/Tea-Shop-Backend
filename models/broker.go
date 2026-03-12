package models

// Broker represents a single broker record
type Broker struct {
	ID         int    `json:"id" gorm:"primaryKey"`
	BrokerName string `json:"broker_name"`
	DomainName string `json:"domain_name"`
}

// BrokerResponseStruct models the standard API response structure
type BrokerResponseStruct struct {
	Status  string   `json:"status"`
	ErrMsg  string   `json:"errMsg,omitempty"`
	Brokers []Broker `json:"brokers,omitempty"`
}

// TableName overrides the table name used by Broker to `ts_brokers`
func (Broker) TableName() string {
	return "ts_brokers_master"
}
