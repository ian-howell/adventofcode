package main

import (
	"fmt"
)

func main() {
	input := "ryyrbvbrorovryoboroborobvyvvvyyryvroyrboooyyooovbrroroobororrobobooyobrvobyovorovbrvbborvoobvroorrvroyoovvbbvooorrvobyvobvyrobbobrrbyorovbyvrbrrbooryyryrrrrovoyooorrboboyvyorbbooorvborvyyborbboroyrvrrrovrboorrovbrvbrobbvbrrrroorovvoyrrbvoorovvoboorvrrboooybrbrrrooorryrooorbryrorovyyryoyrvrrobbbbovvvorrooroyorovoyryvbvobrbvyorobvyvvyrovrrvvbvbyovvyorrrbyrybyrrrvrrovrovorryoyyrryoorbobrrvovyvrbobrvbvrobrovrbbyoryyoobvorrvboybbobrroyvorooyyovrbbvbyovovooyvbrobobbbyybbrvvrvyrrobbbooovoyovrovbobyvvyrooobyrbvrobvooybvbborooryrbbrvbybrrbroorvbyyyrbvrbyororyrryrrrroyoorryvvyoorbovrvrvbyryvboboroorovvbyryoboroobbbybbovyvorbrvorooovyrbbvoyobvrvvboorroooyyrrbrobyvvbobryorybrbbrrborvybrbroovrbvvrvbvrvrrobovvovoyrrrbyryvooyrobvrboroororovorvrrrorvyoorovvbvrborbrbobrovobvybrovvbboyoooyroorrvroyryvbvoorvbbrbbbbyyryyrovyybororbbrrovvrrvvrrvryoyorororoobvbrboobvvyrbyvbrvrorbvoyyoorovbvybbyoyrrrbvvyvvvboorrrvoyryrvrrrybbvyoybrbbvrvyoobybovroboovororyrbrrboyyvyobrvvvorbobbvybryobrybvooobvroobrrorvyryvobooovbrobrrrvrbyrbbrrvorvvryoyrrrorbvbrbbbovroyvoorooorbvybbobvyyryrvovobrbboy"

	f := getFrequencies(input)

	// Eric thinks he's sneaky - there's no g's in my input!
	// for k, v := range f {
	// 	fmt.Println(string(k), v)
	// }

	total :=
		f['r']*6 + 5 + // We start on r, so every r transition costs 6. It costs 5 to transition to v.
			(f['v']-1)*6 + 5 + // The first v is the 5 from the previous line. Every other costs 6, then we spend 5 to jump to b.
			(f['b']-1)*6 + 4 + // There's no g's, so we jump straight to y, which only costs 4.
			(f['y']-1)*6 + 5 +
			(f['o']-1)*6

	fmt.Println(total)
}

func distance(a, b int) int {
	d := b - a
	if b <= a {
		return d + 6
	}
	return d
}

func getFrequencies(input string) map[rune]int {
	f := map[rune]int{}
	for _, c := range input {
		f[c]++
	}
	return f
}
