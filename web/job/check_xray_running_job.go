package job

import "x-ui/web/service"

type CheckSingBoxRunningJob struct {
	singBoxService service.SingBoxService

	checkTime int
}

func NewCheckSingBoxRunningJob() *CheckSingBoxRunningJob {
	return new(CheckSingBoxRunningJob)
}

func (j *CheckSingBoxRunningJob) Run() {
	if j.singBoxService.IsSingBoxRunning() {
		j.checkTime = 0
		return
	}
	j.checkTime++
	if j.checkTime < 2 {
		return
	}
	j.singBoxService.SetToNeedRestart()
}
