package main

import (
	"adventofcode2026/src/utils"
	"fmt"
	"strconv"
	"strings"
)

func Day5Part1(input string) int {
	buttons := toButtons(input)
	buttonsDurations := getButtonsDurations(buttons, map[int]bool{}, 0, 0, func(buttonPressedCount int, _currentDuration int, _alreadySeen bool) bool {
		return buttonPressedCount <= 3
	})
	result := sumKeys(buttonsDurations)
	return result
}

func Day5Part2(input string) int {
	buttons := toButtons(input)
	buttonsDurations := getButtonsDurations(buttons, map[int]bool{}, 0, 0, func(_buttonPressedCount int, currentDuration int, alreadySeen bool) bool {
		return currentDuration < 10000 && !alreadySeen
	})
	result := sumKeys(buttonsDurations)
	return result
}

func getButtonsDurations(buttons []MicrowaveButton, seenDurations map[int]bool, currentDuration int, buttonPressedCount int, shouldExploreButtonDurations func(int, int, bool) bool) map[int]bool {
	for _, button := range buttons {
		resultingDuration := button.Apply(currentDuration)
		alreadySeen := seenDurations[resultingDuration]
		nextButtonPressCount := buttonPressedCount + 1
		if shouldExploreButtonDurations(nextButtonPressCount, resultingDuration, alreadySeen) {
			seenDurations[resultingDuration] = true
			getButtonsDurations(buttons, seenDurations, resultingDuration, nextButtonPressCount, shouldExploreButtonDurations)
		}
	}
	return seenDurations
}

func sumKeys(m map[int]bool) int {
	sum := 0
	for key := range m {
		sum += key
	}
	return sum
}

func toButtons(input string) []MicrowaveButton {
	buttonStrings := strings.Split(input, " ")
	buttons := utils.Map(buttonStrings, toMicrowaveButton)
	return buttons
}

func toMicrowaveButton(buttonString string) MicrowaveButton {
	buttonStringContent := strings.TrimSpace(buttonString[1 : len(buttonString)-1])

	switch {
	case strings.HasPrefix(buttonStringContent, "*"):
		n, err := strconv.Atoi(strings.TrimSpace(buttonStringContent[1:]))
		if err != nil {
			panic("Could not produce ProductMicrowaveButton : " + err.Error())
		}
		return ProductMicrowaveButton{factor: n}

	case strings.HasPrefix(buttonStringContent, "/"):
		n, err := strconv.Atoi(strings.TrimSpace(buttonStringContent[1:]))
		if err != nil {
			panic("Could not produce DivisionMicrowaveButton : " + err.Error())
		}
		return DivisionMicrowaveButton{divisor: n}

	case strings.Contains(buttonStringContent, "->"):
		parts := strings.Split(buttonStringContent, "->")
		if len(parts) != 2 {
			panic("Could not produce ReplaceMicrowaveButton : cannot split into 2 parts : " + buttonStringContent)
		}
		first, errFirst := strconv.Atoi(strings.TrimSpace(parts[0]))
		second, errSecond := strconv.Atoi(strings.TrimSpace(parts[1]))
		if errFirst != nil {
			panic("Could not produce ReplaceMicrowaveButton : " + errFirst.Error())
		}
		if errSecond != nil {
			panic("Could not produce ReplaceMicrowaveButton : " + errSecond.Error())
		}
		return ReplaceMicrowaveButton{toReplace: first, replaceBy: second}

	case len(buttonStringContent) == 1:
		n, err := strconv.Atoi(buttonStringContent)
		if err != nil {
			panic("Could not produce AppendMicrowaveButton : " + err.Error())
		}
		return AppendMicrowaveButton{toAppend: n}

	case buttonStringContent == "oct":
		return OctalMicrowaveButton{}

	case buttonStringContent == "bksp":
		return BackspaceMicrowaveButton{}

	default:
		panic("Unrecognized button : " + buttonStringContent)
	}
}

type MicrowaveButton interface {
	Apply(currentValue int) int
}

type AppendMicrowaveButton struct {
	toAppend int
}

func (append AppendMicrowaveButton) Apply(currentValue int) int {
	return currentValue*10 + append.toAppend
}

type ProductMicrowaveButton struct {
	factor int
}

func (product ProductMicrowaveButton) Apply(currentValue int) int {
	return currentValue * product.factor
}

type DivisionMicrowaveButton struct {
	divisor int
}

func (divison DivisionMicrowaveButton) Apply(currentValue int) int {
	if currentValue == 0 {
		return 0
	}
	return currentValue / divison.divisor
}

type ReplaceMicrowaveButton struct {
	toReplace int
	replaceBy int
}

func (replace ReplaceMicrowaveButton) Apply(currentValue int) int {
	currentValueString := strconv.Itoa(currentValue)
	replacedValueString := strings.ReplaceAll(currentValueString, strconv.Itoa(replace.toReplace), strconv.Itoa(replace.replaceBy))
	result, err := strconv.Atoi(replacedValueString)
	if err != nil {
		panic("Could not replace in " + fmt.Sprintf("%c", currentValue) + " - " + err.Error())
	}
	return result
}

type OctalMicrowaveButton struct{}

func (octal OctalMicrowaveButton) Apply(currentValue int) int {
	currentValueOctal := strconv.FormatInt(int64(currentValue), 8)
	result, err := strconv.ParseInt(currentValueOctal, 10, 0)
	if err != nil {
		panic("Could not parse octal " + string(currentValueOctal))
	}
	return int(result)
}

type BackspaceMicrowaveButton struct{}

func (backspace BackspaceMicrowaveButton) Apply(currentValue int) int {
	if currentValue == 0 {
		return 0
	}
	return currentValue / 10
}
