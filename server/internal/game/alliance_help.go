package game

import "slices"

const (
	// AllianceMaxHelps is how many allies can help one construction job.
	AllianceMaxHelps = 10
	// Each help takes this part of the job's duration off, and never less than a second.
	allianceHelpShare = 100
	allianceHelpMinMs = 1000
)

// AllianceHelp is a member's open call for help with one construction job. It is replaced, never changed in place:
// member snapshots share it.
type AllianceHelp struct {
	VillageID   string     `json:"villageId"`
	JobID       string     `json:"jobId"`
	Building    BuildingID `json:"building"`
	Level       int        `json:"level"`
	CompletesAt int64      `json:"completesAt"`
	StepMs      int64      `json:"stepMs"`
	Helpers     []PlayerID `json:"helpers"`
}

// RequestAllianceHelp asks allies to help the job a village is building now. A member has one open request.
func RequestAllianceHelp(w World, actor PlayerID, villageID string) error {
	v, err := ownsVillage(w, actor, villageID, "request-alliance-help")
	if err != nil {
		return err
	}
	h := w.Human(actor)
	if h == nil || h.Alliance == nil {
		return Rule("notInAlliance", nil)
	}
	Touch(w, v)
	if len(v.BuildQueue) == 0 || v.BuildQueue[0].CompletesAt <= w.Now() {
		return Rule("helpNothing", nil)
	}
	job := v.BuildQueue[0]
	alliance := cloneAlliance(h.Alliance)
	member := allianceMember(alliance, actor)
	if member.Help != nil && member.Help.JobID == job.ID {
		return Rule("helpAsked", nil)
	}
	member.Help = &AllianceHelp{VillageID: v.ID, JobID: job.ID, Building: job.Building, Level: job.TargetLevel,
		CompletesAt: job.CompletesAt, StepMs: max((job.CompletesAt-job.StartedAt)/allianceHelpShare, allianceHelpMinMs),
		Helpers: []PlayerID{}}
	syncAlliance(w, alliance)
	return nil
}

// HelpAlly shortens the job an ally asked about, once per helper.
func HelpAlly(w World, actor, target PlayerID) error {
	h := w.Human(actor)
	if h == nil || h.Alliance == nil {
		return Rule("notInAlliance", nil)
	}
	alliance := cloneAlliance(h.Alliance)
	member := allianceMember(alliance, target)
	if member == nil || target == actor {
		return Rule("invalidAllianceTarget", nil)
	}
	if member.Help == nil {
		return Rule("helpOver", nil)
	}
	help := *member.Help
	if slices.Contains(help.Helpers, actor) {
		return Rule("helpGiven", nil)
	}
	if len(help.Helpers) >= AllianceMaxHelps {
		return Rule("helpFull", nil)
	}
	v := w.Village(help.VillageID)
	if v == nil || v.OwnerID != Ref(target) || len(v.BuildQueue) == 0 || v.BuildQueue[0].ID != help.JobID ||
		v.BuildQueue[0].CompletesAt <= w.Now() {
		return Rule("helpOver", nil)
	}
	Touch(w, v)
	// One millisecond stays, so that the queue still counts the job as started.
	v.BuildQueue[0].CompletesAt = max(w.Now()+1, v.BuildQueue[0].CompletesAt-help.StepMs)
	RescheduleBuildQueue(v, w.Now(), w.Config())
	ScheduleBuildHead(w, v)
	help.CompletesAt = v.BuildQueue[0].CompletesAt
	help.Helpers = append(slices.Clone(help.Helpers), actor)
	member.Help = &help
	syncAlliance(w, alliance)
	return nil
}
