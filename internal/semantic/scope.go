package semantic

// Scope owns local symbols and delegates unresolved names to its parent.
type Scope struct {
	parent  *Scope
	symbols map[string]*Symbol
}

// NewScope creates a lexical scope nested under parent.
func NewScope(parent *Scope) *Scope {
	return &Scope{parent: parent, symbols: make(map[string]*Symbol)}
}

// Define adds symbol unless its name already exists in this scope or an ancestor.
func (scope *Scope) Define(symbol *Symbol) bool {
	if scope == nil || symbol == nil {
		return false
	}
	if _, exists := scope.Resolve(symbol.Name); exists {
		return false
	}
	scope.symbols[symbol.Name] = symbol
	return true
}

// Resolve searches this scope and then each parent.
func (scope *Scope) Resolve(name string) (*Symbol, bool) {
	for current := scope; current != nil; current = current.parent {
		if symbol, ok := current.symbols[name]; ok {
			return symbol, true
		}
	}
	return nil, false
}
