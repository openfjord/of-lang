// SPDX-License-Identifier: Apache-2.0

package lang

import "github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

func findRules(t definitions.RuleType) Rules {
	switch t {
	case definitions.RuleDerivative:
		return Rules{
			Sentence: "DV1", Items: "DV2", Ends: "DV3", EndKinds: "DV4", Vars: "DV5", Scope: "DV6",
			Conds: "DV7", Types: "DV8", Fields: "DV9", NodeKinds: "DV10", Parts: "DV18", Match: "DV19",
			OneKindItem: "DV20", Unused: "DV21", Count: "DV22",
		}
	case definitions.RuleMatches:
		return Rules{
			Sentence: "", Items: "TS5", Ends: "TS6", EndKinds: "TS6", Vars: "TS7", Scope: "TS7",
			Conds: "TS16", Types: "TS8", Fields: "TS8", NodeKinds: "TS8", Parts: "TS11", Match: "TS12",
			OneKindItem: "TS13", Unused: "TS14", Count: "TS17",
		}
	default:
		return Rules{
			Sentence: "CN1", Items: "CN2", Ends: "CN3", EndKinds: "CN4", Vars: "CN5", Scope: "CN6",
			Conds: "CN7", Types: "CN8", Fields: "CN9", NodeKinds: "CN10", Parts: "CN15", Match: "CN16",
			OneKindItem: "CN17", Unused: "CN18", Count: "CN19",
		}
	}
}
