package ports

// Authorizer определяет контракт для проверки прав доступа.
type Authorizer interface {
	Enforce(role, resource, action string) (bool, error)
	AddPolicy(role, resource, action string) (bool, error)
	RemovePolicy(role, resource, action string) (bool, error)
}
