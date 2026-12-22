package sddstatus

// reportArtifactStore sets the store the phases persist to. In Axiom SDD
// artifacts always live in both stores (RF-PRE-12), so a file-backed resolution
// is reported as hybrid whether the workspace declares nothing or openspec. It
// decides only what is reported: where status READS from is shouldTryEngram's
// decision.
//
// A declared hybrid is ONE store, also for the change that happened to resolve
// from its Engram half. A change that exists only in Engram without a
// declaration has no change folder, so it keeps reporting engram.
func reportArtifactStore(status *Status, declared ArtifactStore, declaredOK bool) {
	fileBacked := status.ArtifactStore == ArtifactStoreOpenSpec && (!declaredOK || declared == ArtifactStoreOpenSpec)
	declaredHybrid := declaredOK && declared == ArtifactStoreHybrid && status.ArtifactStore != ArtifactStoreNone
	if !fileBacked && !declaredHybrid {
		return
	}
	status.ArtifactStore = ArtifactStoreHybrid
	// The phase instructions were rendered with the resolved store and name it.
	if status.PhaseInstructions != nil {
		instructions := renderPhaseInstructions(*status)
		status.PhaseInstructions = &instructions
	}
}
