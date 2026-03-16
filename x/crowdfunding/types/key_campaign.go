package types

import "encoding/binary"

var _ binary.ByteOrder

const (
    // CampaignKeyPrefix is the prefix to retrieve all Campaign
	CampaignKeyPrefix = "Campaign/value/"
)

// CampaignKey returns the store key to retrieve a Campaign from the index fields
func CampaignKey(
index string,
) []byte {
	var key []byte
    
    indexBytes := []byte(index)
    key = append(key, indexBytes...)
    key = append(key, []byte("/")...)
    
	return key
}
