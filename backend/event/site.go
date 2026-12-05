package event

func Site() []string {
	return append(append(Shop(), Plan()...), Account()...)
}
