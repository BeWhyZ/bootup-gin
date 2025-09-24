package conf

type DvaKey string

const (
	DvaKeyLlmPrompts   = DvaKey("llm_prompts.json")
	DvaKeyConfig       = DvaKey("conf.json.secret")
	DvaKeyInternalUser = DvaKey("internal_users.json.secret")
)

var dvaConfigList = []DvaKey{DvaKeyConfig, DvaKeyLlmPrompts, DvaKeyInternalUser}

var dvaConfigs = map[DvaKey]struct {
	Encoding    Encoding
	Destination any
}{
	DvaKeyConfig: {
		Encoding:    EncodingJson,
		Destination: &ConfigIns,
	},
	DvaKeyLlmPrompts: {
		Encoding:    EncodingJson,
		Destination: &PromptsConfIns.prompts,
	},
	DvaKeyInternalUser: {
		Encoding:    EncodingJson,
		Destination: &InternalUsersIns.users,
	},
}
