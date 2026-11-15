module ignore

go 1.27

ignore ./junk

ignore (
	deep // every directory named deep
	"./quoted"
)
