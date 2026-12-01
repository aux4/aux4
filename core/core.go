package core

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func ReadPackage(path string) (Package, error) {
	var pack Package

	data, err := os.ReadFile(path)
	if err != nil {
		return pack, InternalError("Error loading aux4 file "+path, err)
	}

	err = json.Unmarshal(data, &pack)
	if err != nil {
		return pack, InternalError("Error parsing aux4 file", err)
	}

	return pack, nil
}

func WritePackage(path string, pack Package) error {
	data, err := json.Marshal(pack)
	if err != nil {
		return InternalError("Error marshalling package", err)
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return InternalError("Error writing package", err)
	}

	return nil
}

type Package struct {
	Type         string          `json:"type,omitempty"`
	Private      *bool           `json:"private,omitempty"`
	Cloud        json.RawMessage `json:"cloud,omitempty"`
	Path         string          `json:"-"`
	Repository   string          `json:"repository,omitempty"`
	Scope        string          `json:"scope"`
	Name         string          `json:"name"`
	Version      string          `json:"version"`
	License      string          `json:"license"`
	Description  string          `json:"description"`
	Git          string          `json:"git"`
	Website      string          `json:"website"`
	Dependencies []string        `json:"dependencies"`
	System       [][]string      `json:"system"`
	Platforms    []string        `json:"platforms"`
	Distribution []string        `json:"dist"`
	Tags         []string        `json:"tags"`
	Profiles     []Profile       `json:"profiles"`
	Hooks        []Hook          `json:"hooks,omitempty"`
}

func (pack *Package) GetProfile(name string) (*Profile, bool) {
	for _, profile := range pack.Profiles {
		if profile.Name == name {
			return &profile, true
		}
	}
	return nil, false
}

type Profile struct {
	Name     string    `json:"name"`
	Commands []Command `json:"commands"`
}

func (profile *Profile) GetCommand(name string) (*Command, bool) {
	for _, command := range profile.Commands {
		if command.Name == name {
			return &command, true
		}
	}
	return nil, false
}

type Command struct {
	Name    string        `json:"name"`
	Execute []string      `json:"execute"`
	Help    *CommandHelp  `json:"help"`
	Private bool          `json:"private"`
	NoHooks bool          `json:"noHooks,omitempty"`
	Render  CommandRender `json:"render,omitempty"`
	Ref     CommandRef    `json:"ref"`
}

type Hook struct {
	Command string            `json:"command"`
	Order   int               `json:"order,omitempty"`
	Params  map[string]string `json:"params,omitempty"`
	Before  []string          `json:"before,omitempty"`
	Replace []string          `json:"replace,omitempty"`
	After   []string          `json:"after,omitempty"`
	Error   []string          `json:"error,omitempty"`
}

type CommandRender map[string]string

func (command *Command) SetRef(Path string, Package string, Profile string) {
	command.Ref = CommandRef{
		Path:    Path,
		Dir:     filepath.Dir(Path),
		Package: Package,
		Profile: Profile,
	}
}

type CommandRef struct {
	Path    string `json:"path"`
	Dir     string `json:"dir"`
	Package string `json:"package"`
	Profile string `json:"profile"`
}

type CommandHelp struct {
	Text       string                 `json:"text"`
	Variables  []*CommandHelpVariable `json:"variables"`
	HasMan     bool                   `json:"hasMan"`
	HasExample bool                   `json:"hasExample"`
}

func (help *CommandHelp) GetVariable(name string) (*CommandHelpVariable, bool) {
	if help == nil || help.Variables == nil {
		return nil, false
	}

	for _, variable := range help.Variables {
		if variable.Name == name {
			return variable, true
		}
	}
	return nil, false
}

type CommandHelpVariable struct {
	Name     string   `json:"name"`
	Text     string   `json:"text"`
	Default  *string  `json:"default"`
	Type     string   `json:"type,omitempty"`
	Arg      bool     `json:"arg"`
	Multiple bool     `json:"multiple"`
	Hide     bool     `json:"hide"`
	Encrypt  bool     `json:"encrypt"`
	Private  bool     `json:"private"`
	Env      string   `json:"env"`
	Options  []string `json:"options"`
}

// VisibleVariables returns the variables a user should be shown. A private
// variable still resolves like any other -- it can be passed, has its default,
// and binds to env and config -- it is simply not advertised.
//
// This is not the same as hide, which masks a variable's value when prompting
// and leaves the variable itself listed in the help.
func (help *CommandHelp) VisibleVariables() []*CommandHelpVariable {
	if help == nil || help.Variables == nil {
		return nil
	}

	visible := make([]*CommandHelpVariable, 0, len(help.Variables))
	for _, variable := range help.Variables {
		if !variable.Private {
			visible = append(visible, variable)
		}
	}
	return visible
}
