package models

import "fmt"

type Commands struct {
	Diff  []string
	Get   []string
	Apply []string
}

func GetCommands(md []ManifestDetailed, aggregate bool) (Commands, error) {
	var res Commands
	mp := make(map[string]bool)
	for _, m := range md {
		mp[m.Kind] = true

		diffCmd, err := m.GetCmd(CmdDiff)
		if err != nil {
			return res, err
		}

		res.Diff = append(res.Diff, diffCmd)

		getCmd, err := m.GetCmd(CmdGet)
		if err != nil {
			return res, err
		}

		res.Get = append(res.Get, getCmd)

		applyCmd, err := m.GetCmd(CmdApply)
		if err != nil {
			return res, err
		}

		res.Apply = append(res.Apply, applyCmd)
	}

	// TODO: refactor to use func (m Manifest) GetCmd(cmdType) ?
	if aggregate {
		res.Diff = []string{}
		res.Apply = []string{}
		res.Get = []string{}

		for kind := range mp {
			res.Diff = append(res.Diff, fmt.Sprintf("kubectl diff -f out/%v/%v.yaml", kind, kind))
			res.Apply = append(res.Apply, fmt.Sprintf("kubectl apply -f out/%v/%v.yaml", kind, kind))
			res.Get = append(res.Get, fmt.Sprintf("kubectl get -oyaml -f out/%v/%v.yaml", kind, kind))
		}

	}

	return res, nil

}
