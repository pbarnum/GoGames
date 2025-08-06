package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// 	"unicode/utf8" // For accurate string length with Unicode
// )

// // MenuState constants for different states
// type MenuState int

// const (
// 	MainMenu MenuState = iota + 1
// 	GameMenu
// 	StatsMenu
// 	OptionsMenu
// 	PlayerMenu
// 	ResetMenu
// 	DeleteMenu
// 	QuitMenu
// )

// // Menu handles the display and interaction for different game menus.
// type Menu struct {
// 	width       int
// 	padding     int
// 	colPadding  int
// 	border      string
// 	currentMenu MenuState
// 	reader      *bufio.Reader // For reading user input
// }

// // NewMenu creates and initializes a new Menu instance.
// func NewMenu() *Menu {
// 	m := &Menu{
// 		width:       58,
// 		padding:     5,
// 		colPadding:  2,
// 		currentMenu: MainMenu,
// 		reader:      bufio.NewReader(os.Stdin), // Initialize reader for input
// 	}

// 	// Construct the border string
// 	m.border = "+"
// 	for i := 0; i < m.width; i++ {
// 		m.border += "-"
// 	}
// 	m.border += "+"

// 	return m
// }

// // SetCurrentMenu sets the active menu.
// func (m *Menu) SetCurrentMenu(menu MenuState) {
// 	// In Go, it's common to validate inputs. You could add a check here
// 	// to ensure 'menu' is one of the defined constants if desired.
// 	m.currentMenu = menu
// }

// // GetCurrentMenu returns the name of the currently active menu.
// func (m *Menu) GetCurrentMenu() MenuState {
// 	return m.currentMenu
// }

// // PrintMenu orchestrates printing the correct menu based on the current state.
// // It uses a variadic argument `args` to pass menu-specific data.
// func (m *Menu) PrintMenu(args ...interface{}) {
// 	// In Go, there's no direct equivalent of Python's getattr for methods.
// 	// We use a switch statement or a map of functions.
// 	// A switch is more readable for a fixed set of known menus.

// 	switch m.currentMenu {
// 	case MainMenu:
// 		// Expecting playerName as the first argument
// 		playerName := ""
// 		if len(args) > 0 {
// 			if pn, ok := args[0].(string); ok {
// 				playerName = pn
// 			}
// 		}
// 		m.mainMenu(playerName)
// 	case GameMenu:
// 		// Expecting 4 card values for the game menu
// 		var cards [4]interface{} // Using interface{} for flexibility
// 		if len(args) > 0 {
// 			if cardArgs, ok := args[0].([]interface{}); ok && len(cardArgs) == 4 {
// 				copy(cards[:], cardArgs)
// 			}
// 		}
// 		m.gameMenu(cards[0], cards[1], cards[2], cards[3])
// 	case StatsMenu:
// 		// Expecting stats as a 2D slice
// 		var stats [][]string // Assuming stats are strings for simplicity
// 		if len(args) > 0 {
// 			if s, ok := args[0].([][]string); ok { // Or [][]interface{} if types vary
// 				stats = s
// 			}
// 		}
// 		m.statsMenu(stats)
// 	case OptionsMenu:
// 		m.optionsMenu()
// 	case QuitMenu:
// 		confirm := false
// 		if len(args) > 0 {
// 			if c, ok := args[0].(bool); ok {
// 				confirm = c
// 			}
// 		}
// 		m.quitMenu(confirm)
// 	// Add cases for other menus (STATS, OPTIONS, PLAYER, RESET, DELETE)
// 	default:
// 		fmt.Printf("Error: No handler for menu '%s'\n", m.currentMenu)
// 	}
// }

// // GetInput prompts the user for input and returns the trimmed string.
// // `lower` can be passed in `kwargs` (Go's map[string]interface{}) to control
// // whether the input is converted to lowercase.
// func (m *Menu) GetInput(inputText string, opts ...map[string]interface{}) string {
// 	fmt.Printf("\n%s", inputText)
// 	input, _ := m.reader.ReadString('\n')
// 	value := strings.TrimSpace(input)

// 	lower := true // Default to true, matching Python's behavior
// 	if len(opts) > 0 {
// 		if val, ok := opts[0]["lower"].(bool); ok {
// 			lower = val
// 		}
// 	}

// 	if lower {
// 		value = strings.ToLower(value)
// 	}
// 	return value
// }

// // HasMenu checks if there is a current menu set.
// func (m *Menu) HasMenu() bool {
// 	return m.currentMenu != 0
// }

// // titleLengthIsGood checks if the title fits within the available width.
// func (m *Menu) titleLengthIsGood(title string) bool {
// 	// Using utf8.RuneCountInString for accurate character count with Unicode
// 	return utf8.RuneCountInString(title) < (m.width - m.padding*2)
// }

// // findClosestSpace finds the nearest space character around an index.
// func (m *Menu) findClosestSpace(title string, index int) int {
// 	if index < 0 || index >= len(title) {
// 		return index // Out of bounds, return original index
// 	}
// 	if title[index] == ' ' {
// 		return index
// 	}

// 	runes := []rune(title) // Work with runes for accurate character indexing
// 	targetIndex := index

// 	before := targetIndex - 1
// 	after := targetIndex + 1

// 	for before >= 0 || after < len(runes) {
// 		if before >= 0 && runes[before] == ' ' {
// 			return before
// 		}
// 		if after < len(runes) && runes[after] == ' ' {
// 			return after
// 		}
// 		before--
// 		after++
// 	}
// 	return targetIndex // No space found, return original index
// }

// // formatTitle recursively formats a title to fit within the menu width.
// func (m *Menu) formatTitle(title string, split int) []string {
// 	if m.titleLengthIsGood(title) {
// 		return []string{title}
// 	}

// 	var titles []string
// 	titleLength := utf8.RuneCountInString(title)
// 	segmentLength := titleLength / split

// 	runes := []rune(title)
// 	currentIndex := 0

// 	for i := 0; i < split; i++ {
// 		endIndex := currentIndex + segmentLength
// 		if i == split-1 { // Last segment takes the rest
// 			titles = append(titles, string(runes[currentIndex:]))
// 			break
// 		}

// 		// Find a good split point (closest space)
// 		splitPoint := m.findClosestSpace(title, endIndex)
// 		if splitPoint <= currentIndex { // If no space found or splitPoint is at or before current index
// 			splitPoint = endIndex // Fallback to hard split
// 		}

// 		segment := string(runes[currentIndex:splitPoint])
// 		titles = append(titles, segment)
// 		currentIndex = splitPoint
// 		for currentIndex < len(runes) && runes[currentIndex] == ' ' { // Skip spaces
// 			currentIndex++
// 		}
// 	}

// 	// Check if any segment is still too long; if so, re-format with more splits
// 	for _, s := range titles {
// 		if !m.titleLengthIsGood(s) {
// 			return m.formatTitle(title, split+1)
// 		}
// 	}

// 	return titles
// }

// // addPadding adds appropriate padding to a string to center it within the menu width.
// func (m *Menu) addPadding(s string) string {
// 	// Using utf8.RuneCountInString for character count
// 	s = strings.Repeat(" ", m.padding) + s + strings.Repeat(" ", m.padding)
// 	currentLen := utf8.RuneCountInString(s)

// 	addToEnd := true
// 	for currentLen < m.width {
// 		if addToEnd {
// 			s += " "
// 		} else {
// 			s = " " + s
// 		}
// 		addToEnd = !addToEnd
// 		currentLen++
// 	}
// 	return s
// }

// // PrintTitle prints a formatted title block with borders.
// func (m *Menu) PrintTitle(title string) {
// 	var titles []string
// 	if strings.Contains(title, "\n") {
// 		titles = strings.Split(title, "\n")
// 	} else {
// 		titles = m.formatTitle(title, 2)
// 	}

// 	fmt.Println(m.border)
// 	for _, s := range titles {
// 		fmt.Printf("|%s|\n", m.addPadding(s))
// 	}
// 	fmt.Println(m.border + "\n")
// }

// // getFormattedTableObj creates a map representing a formatted table.
// func (m *Menu) getFormattedTableObj(data [][]string, widths []int) map[string]interface{} {
// 	return map[string]interface{}{
// 		"table":    data,
// 		"colWidth": widths,
// 	}
// }

// // formatTable calculates column widths for a given table.
// func (m *Menu) formatTable(table [][]string) map[string]interface{} {
// 	if len(table) == 0 || len(table[0]) == 0 {
// 		return m.getFormattedTableObj(table, []int{})
// 	}

// 	colWidths := make([]int, len(table[0]))
// 	formatted := m.getFormattedTableObj(table, colWidths)

// 	for r := 0; r < len(table); r++ {
// 		for c := 0; c < len(table[r]); c++ {
// 			cellContent := table[r][c] // Already a string
// 			cellLen := utf8.RuneCountInString(cellContent)
// 			if formatted["colWidth"].([]int)[c] < cellLen {
// 				formatted["colWidth"].([]int)[c] = cellLen
// 			}
// 		}
// 	}
// 	return formatted
// }

// // PrintTable prints a formatted table with borders.
// func (m *Menu) PrintTable(table map[string]interface{}) {
// 	colWidths, ok := table["colWidth"].([]int)
// 	if !ok {
// 		fmt.Println("Error: 'colWidth' not found or not a []int in table object.")
// 		return
// 	}
// 	tableData, ok := table["table"].([][]string)
// 	if !ok {
// 		fmt.Println("Error: 'table' not found or not a [][]string in table object.")
// 		return
// 	}

// 	totalPadding := len(colWidths) * (m.colPadding * 2)
// 	sumOfColValues := 0
// 	for _, w := range colWidths {
// 		sumOfColValues += w
// 	}
// 	numberOfDividers := len(colWidths) - 1
// 	if numberOfDividers < 0 {
// 		numberOfDividers = 0
// 	}
// 	tableWidth := totalPadding + sumOfColValues + numberOfDividers
// 	border := "+" + strings.Repeat("-", tableWidth) + "+"
// 	padding := strings.Repeat(" ", m.colPadding)

// 	fmt.Println(border)
// 	for r := 0; r < len(tableData); r++ {
// 		rowString := "|"
// 		for c := 0; c < len(tableData[r]); c++ {
// 			value := tableData[r][c]
// 			// Calculate spaces needed to pad to column width
// 			spacesNeeded := colWidths[c] - utf8.RuneCountInString(value)
// 			spaces := strings.Repeat(" ", spacesNeeded)
// 			rowString += padding + value + spaces + padding + "|"
// 		}
// 		fmt.Println(rowString)
// 		fmt.Println(border)
// 	}
// }

// // mainMenu displays the main game menu.
// func (m *Menu) mainMenu(playerName string) {
// 	m.PrintTitle(fmt.Sprintf("Welcome to AcesUp\nWritten by Patrick Barnum\nBuild %s", "Version"))

// 	fmt.Printf("Currently playing as \"%s\"\n\n", playerName)

// 	fmt.Println("Please select an option from the following menu:")
// 	fmt.Println("[N]ew game")
// 	fmt.Println("[S]tatistics")
// 	fmt.Println("[R]eset statistics")
// 	fmt.Println("[O]ptions")
// 	fmt.Println("[C]hange Player")
// 	fmt.Println("[T]op 10 scores") // Note: The Python code has 'T' for Top, but no handler for it.
// 	fmt.Println("[Q]uit")

// 	userInput := m.GetInput("Enter your choice: ")
// 	switch userInput {
// 	case "n":
// 		m.SetCurrentMenu(GameMenu)
// 	case "s":
// 		m.SetCurrentMenu(StatsMenu)
// 	case "r":
// 		m.SetCurrentMenu(ResetMenu)
// 	case "o":
// 		m.SetCurrentMenu(OptionsMenu)
// 	case "c":
// 		m.SetCurrentMenu(PlayerMenu)
// 	case "t":
// 		// m.SetCurrentMenu(MenuTop) // Assuming you'd have a MenuTop constant
// 		fmt.Println("Top 10 scores functionality not yet implemented.")
// 	case "q":
// 		m.SetCurrentMenu(QuitMenu)
// 	default:
// 		fmt.Println("Invalid input. Please try again.")
// 	}
// }

// // gameMenu displays options during a game.
// // Expects four card values (can be nil for empty slots).
// func (m *Menu) gameMenu(card1, card2, card3, card4 interface{}) string {
// 	fmt.Println("Actions:")

// 	// Go's fmt.Sprintf handles nil values gracefully by printing "<nil>" or an empty string for pointers.
// 	if card1 != nil {
// 		fmt.Printf("[mv|rm 1] %v\n", card1)
// 	}
// 	if card2 != nil {
// 		fmt.Printf("[mv|rm 2] %v\n", card2)
// 	}
// 	if card3 != nil {
// 		fmt.Printf("[mv|rm 3] %v\n", card3)
// 	}
// 	if card4 != nil {
// 		fmt.Printf("[mv|rm 4] %v\n", card4)
// 	}

// 	fmt.Println("[U]ndo last action")
// 	fmt.Println("[D]eal again")
// 	fmt.Println("[Q]uit game")
// 	return m.GetInput("What would you like to do? ")
// }

// // optionsMenu is a placeholder for options.
// func (m *Menu) optionsMenu() {
// 	// Implementation for options menu
// 	fmt.Println("Options menu (not yet implemented)")
// 	m.SetCurrentMenu(MainMenu) // Return to main after showing message
// }

// // statsMenu displays player statistics in a formatted table.
// func (m *Menu) statsMenu(stats [][]string) {
// 	m.PrintTitle("Player Statistics\n")

// 	// Format the data and get it ready for printing
// 	formattedStats := m.formatTable(stats)

// 	// Print the table
// 	m.PrintTable(formattedStats)

// 	m.SetCurrentMenu(MainMenu)
// }

// // quitMenu handles the quit confirmation.
// func (m *Menu) quitMenu(confirm bool) {
// 	if !confirm {
// 		m.SetCurrentMenu(0)
// 		return
// 	}

// 	answer := m.GetInput("Are you sure you want to quit? [y/n] ")
// 	if answer == "n" || answer == "no" {
// 		m.SetCurrentMenu(MainMenu)
// 	} else if answer == "y" || answer == "yes" {
// 		m.SetCurrentMenu(0)
// 	}
// }
