package runtime

import "gopkg.in/yaml.v3"

// yamlUnmarshal wraps yaml.Unmarshal to avoid import in other files.
func yamlUnmarshal(data []byte, v interface{}) error {
	return yaml.Unmarshal(data, v)
}
