package rich

import "errors"

var (
	// ErrInvalidInput 대화형 입력이 허용된 형식/범위를 벗어났을 때 사용하는 센티널 오류입니다.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNoChoices 선택지 목록이 비어 있을 때 사용하는 센티널 오류입니다.
	ErrNoChoices = errors.New("no choices provided")
)
