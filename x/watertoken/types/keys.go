package types

const (
	// ModuleName defines the module name
	ModuleName = "watertoken"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_watertoken"

    
)

var (
	ParamsKey = []byte("p_watertoken")
)



func KeyPrefix(p string) []byte {
    return []byte(p)
}
