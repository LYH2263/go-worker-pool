package job

type Job struct{ Name string }

func (j *Job) Run() string {
	if j == nil {
		return ""
	}
	return j.Name
}
