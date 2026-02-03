package rooms

type FilterRest struct {
	Status   int      `form:"status"`
	Floors   []int    `form:"floors"`
	Capacity []int    `form:"capacity"`
	Names    []string `form:"names"`
}
