package types

const (
	// ModuleName defines the module name
	ModuleName = "projectregistry"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_projectregistry"

    
)

var (
	ParamsKey = []byte("p_projectregistry")
)



func KeyPrefix(p string) []byte {
    return []byte(p)
}

const (
	ProjectKey= "Project/value/"
	ProjectCountKey= "Project/count/"
)
