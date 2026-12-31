package scaffold

import "path"

// kind 描述一种内容种类：落在哪棵树、落成什么形态、写什么内容。
// 这张表是「内容区结构」的唯一权威；加一种种类只需要加一行。
type kind struct {
	// name 是命令行上的种类名。
	name string
	// root 是内容区里的那棵树，用斜杠分隔，便于跨平台输出。
	root string
	// dirEntry 非空时条目是一个目录，目录里放这个入口文件。
	dirEntry string
	// content 生成条目内容。
	content func() string
	// grouped 表示主题与条目之间还有一层（作业名）。
	grouped bool
	// numbered 表示条目名带两位题号，编号由工具按所在目录的现状分配。
	numbered bool
	// argLabel 是条目那一个位置参数在用法提示里的名字，缺省叫 name。
	argLabel string
}

// relPath 给出条目相对于仓库根的路径。
func (k kind) relPath(topic, group, name string) string {
	base := path.Join(k.root, topic)
	if group != "" {
		base = path.Join(base, group)
	}

	return path.Join(base, name, k.dirEntry)
}

// argName 是条目那一个位置参数在提示里叫什么。
func (k kind) argName() string {
	if k.argLabel == "" {
		return "name"
	}

	return k.argLabel
}

// argCount 是这种种类需要的位置参数个数：分组的种类多一层作业名。
func (k kind) argCount() int {
	if k.grouped {
		return 3
	}

	return 2
}

// usageLine 是这种种类在出错时给出的用法提示。
func (k kind) usageLine() string {
	args := "<topic> <" + k.argName() + ">"
	if k.grouped {
		args = "<topic> <homework> <" + k.argName() + ">"
	}

	return "scaffold " + k.name + " [--dry-run] " + args
}

var kinds = []kind{
	{
		name:     "exercise",
		root:     "src/homework",
		dirEntry: "main.go",
		content:  exerciseContent,
		grouped:  true,
		numbered: true,
		argLabel: "slug",
	},
}

func lookupKind(name string) (kind, bool) {
	for _, k := range kinds {
		if k.name == name {
			return k, true
		}
	}

	return kind{}, false
}
