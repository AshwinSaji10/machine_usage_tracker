package schema

type Field struct {
	Name             string `json:"name"`
	Type             string `json:"type"`
	Required         bool   `json:"required"`
	RequiredOnCreate bool   `json:"requiredOnCreate,omitempty"`
	StoredAs         string `json:"-"`
	Target           string `json:"target,omitempty"`
	LabelField       string `json:"labelField,omitempty"`
}

type Collection struct {
	Name    string  `json:"name"`
	Fields  []Field `json:"fields"`
	IDField string  `json:"idField,omitempty"`
}

// The registry controls the collection names and display order used by the API.
var models = []Model{
	describe[User]("users"),
	describe[Role]("roles"),
	describe[Permission]("permissions"),
}

func Collections() []Collection {
	collections := make([]Collection, len(models))
	for i, model := range models {
		collections[i] = model.Collection
	}
	return collections
}

func Lookup(name string) (Model, bool) {
	for _, model := range models {
		if model.Name == name {
			return model, true
		}
	}
	return Model{}, false
}
