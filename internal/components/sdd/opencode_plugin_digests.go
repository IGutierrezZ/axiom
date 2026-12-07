package sdd

import (
	"crypto/sha256"
	"encoding/hex"
)

// historicalOpenCodePluginDigests lists the sha256 of every earlier embedded
// revision of the managed OpenCode plugins, keyed by plugin file and asset
// generation ("v1" is opencode/plugins/, "v2" is opencode/plugins-v2/). The
// current embedded revision is deliberately not listed. A copy installed under
// OpenCode v2 whose bytes match one of them is an unmodified earlier managed
// copy, so it is safe to replace with the current asset; any other bytes are
// treated as user-owned and preserved.
// Digests come from `git show <commit>:<asset> | sha256sum` over the full history
// of each asset path; the plugins never lived under a different path. A plugin
// that gains a new revision must add the digest of the one it replaces here.
var historicalOpenCodePluginDigests = map[string]map[string][]string{
	// Plugin nuevo (inc-25, RF-BRA-23): no hay ninguna revisión anterior que reconocer. La entrada
	// vacía existe porque la tabla se indexa por plugin gestionado; la primera revisión que lo
	// sustituya deberá añadir aquí el resumen de esta.
	"axiom-branch-guard.ts": {
		"v2": {
			"5c18a72a6083739791d6690e1e95c2b35277a84ed357355a662a3322e8046fd3", // 9181af32
		},
	},
	"skill-registry.ts": {
		"v1": {
			"12dcf0eb388ebbb000d8ac318b906a3ab3f7880049fcc0ceed2012143271c4cd", // 8c2f2633
			"5225a5fa9addd6cf8263b645b824c4c4dc1eb4b3b5c740f15ce50de74aab5729", // a1bffc1d
			"af143abb8250087431110739af3e6ae7b16c963f200968b777e1f38b3e58d8ff", // 0efb8b92
			"b24f83e90d455807dbd122f12a953952e7ff6550e3a0d733030c22843f0ce148", // 682d3fe4
			"d402d2414b3c9ec5b31cad6f85787d152037e76148c3cea18fd443c1d7f5eab4", // e23b27b6
			"9fb2486c7cd25722adc1511b9b2ec5926530d8479eaf7dc0ec375b901d923766", // 0873b436
			"22c531f86b5439946f87e69eb20a6577673fe1beda8ba8b2bb168fbb32aa1d46", // a9c15a8c
			"26791abac81ab79e0f6b7ba38b880f9750a5aad1ac480cb8506e0f64baa77c31", // c8820776
		},
		"v2": {
			"c2b4382c014c2c15d4b18c70df8d65c272e557d2639e2b2f1ad8d9236142dc48", // 5a395e45
			"f698f04ce87f87675d9a1dc13674a3ab618ffc5ba5d5a674e19b78ce75116238", // 79e44f43
			"8b4d4aedd96e4384753150ccf7b41858036eb81297b4c95928ada187db2f8611", // 68390a96
			"836e5ab460496a7d32dde2cf56d0dc38e361e2a27e8c4d731fe378bc8fcc6bfd", // c8820776
		},
	},
	"model-variants.ts": {
		"v1": {
			"1e7e9c8f3b45ba89a9a9de96425e1dd1edcd5b0efd8c9cd7cb4a53c64812c606", // d45d4583
			"47bad2b6a0ebc13cb921174b8b2d61628767b312edd2373a426b6979e5df170d", // 07a455fb
			"603585f4dfb83cf991a16b1b48c58a3bf687e08dbfc9161a9102432c1a7a7c80", // af73567c
			"a54d36130a695ef1383f0e8bb6c559e99a48aceda52170f51a051324321fa741", // 3a30b25f
			"f34c4e9c33848d5c34792a65a36a2279063ccb8e071f24cb6d9b2e83bce6e01b", // a517efde
			"fdcbf9c6e4c398216c32394abf4c1ee2f9ed17eb96b1238c226bf5dd6a08416f", // 27fc25ec
			"52367d825a500d97c066af36f13fb8ca58ce85c7f156a7d4d05478d5e645bec1", // 3c55c493
			"ad88348ee64c5632fc99fc13f9bb5851803edabd52c1ebfe6c6025d3cbb75af2", // 0873b436
		},
		"v2": {
			"6c894d141b97b67f2689b41afc79579ce3be2f3aa57aa2de9586645fbf0b18f4", // 3c55c493
			"11557954fe39155337b717b689b4be759cc641fbccbd1c1b97f0214d754cec64", // ca458a6c
		},
	},
	"sdd-task-result-artifacts.ts": {
		"v1": {
			"0c514e085be33de5871da15bd2b021aea286676c2a4b723c31ba02b8acd8833d", // 7271ff29
			"5b259f9fa61cd79589cc8c408721a27f35d0134ecc5e7326b2a4a9e38b2e5ef0", // 386e0cc0
			"604d71f4eb0e2432c85e761e89bb0cf6343fc5a803d7bf6ba8f1a13dc63cd443", // 77c7523f
			"84dee6b9b72b3faa7e723531d4f2c50f3c8293115bd550ba1312448f88918ab4", // 98aea408
			"9440325b6ea325804f4972a993cbb457b7babe0085010a47e16c00763afb9c5f", // cfc87f6e
			"a571b08f05c6f0d3726fbbd0144b387d2b139c4a701f398d7c7d2044878dd3d5", // 3c3b8a02
			"b8f1cdcfe38df960d37d8700eb6a9875335302761bfca1d0d10df02b4c18b7d4", // 3b3ca3d3
			"bfd291ff60c7d186d3e727327a9cc038a8ac4275128bcb8b406cb322858eb6f6", // 229332a8
			"c6e03fc1c7a03725cc1645b8285018f5dacd53fba8eb03cd51dfb26fe63fc28e", // 43094d2d
			"e497b37070f5178fcab110bd964b7fd0af6e299c467eb630093f9c4d9ca7e404", // 7a45a34c
			"58b631f746885f8aeb2f9ab1a3748a87675f20a75a3c1f6cde7fad588f4d1cea", // 020de4a2
		},
		"v2": {
			"14457d4666937185349e4c64c44610493f690405e0afb3e32b352c6e2d772156", // 98aea408
			"2c49d774b21edaf7bd6ffb9d3447d9dd54828dce6dd846fcc49274173bebd3ca", // 5a395e45
			"8c8bf972f4334dba3f8c947ef9b82eb34d6e931828887fb41b31271bd333d155", // 43094d2d
			"bbc54a174975eb52a2fe92794bf49dcb9b3d979bfdd4bb9414a5aaf141f48e10", // 77c7523f
			"e12ef869fafafb8022a89bfc88a73c312c76b63dc26199d293f602e4355de188", // 386e0cc0
			"51cdbafab7c66e74b9e4dbc6742420b4b5dc6f3231b39fc44133ef5ba4f95fc4", // 020de4a2
		},
	},
}

// isHistoricalOpenCodePlugin reports whether data is a known earlier managed
// revision of the named plugin, in either asset generation.
func isHistoricalOpenCodePlugin(name string, data []byte) bool {
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	for _, digests := range historicalOpenCodePluginDigests[name] {
		for _, known := range digests {
			if known == digest {
				return true
			}
		}
	}
	return false
}
