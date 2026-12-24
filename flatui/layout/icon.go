package layout

// IconName is a shape a GUI draws for an Icon. Names are shapes, not
// meanings: the app decides what a chevron or a dot stands for. The set
// grows when a sample needs a new shape.
type IconName int

const (
	// IconNone draws the Text, in a GUI too.
	IconNone IconName = iota
	IconChevronRight
	// IconDisclosureClosed and IconDisclosureOpen are the filled triangles
	// of a collapsed (▸) and expanded (▾) tree row.
	IconDisclosureClosed
	IconDisclosureOpen
	// IconDot is a filled circle (●), IconCircle an outlined one (○).
	IconDot
	IconCircle
	// IconBlank draws nothing in a GUI, keeping its columns: for terminal-only
	// decoration, such as the Powerline caps of a tab.
	IconBlank

	// The shapes below are drawn 0.7 of a line high, centered in the icon's
	// box: give them two columns (the terminal glyph and a space, such as
	// "✓ ") so a GUI has room to draw them. The chevrons are the exception:
	// they match IconChevronRight, in the first column.

	IconCheck   // ✓
	IconClose   // ✕
	IconPlus    // +
	IconMinus   // −
	IconSearch  // a magnifying glass
	IconGear    // ⚙
	IconInfo    // ⓘ, an i in a circle
	IconWarning // ⚠, an ! in a triangle
	IconError   // an ✕ in a circle
	IconArrowUp
	IconArrowDown
	IconArrowLeft
	IconArrowRight
	IconChevronLeft
	IconChevronUp
	IconChevronDown
	IconEllipsis // …
	IconFolder
	IconFile
	// Media and app shapes: play (▶), pause (⏸), previous and next track
	// (⏮ ⏭), shuffle (⇄), repeat (↻), a speaker (🔈), a house (⌂), and a
	// heart filled (♥) and outlined (♡).
	IconPlay
	IconPause
	IconPrevious
	IconNext
	IconShuffle
	IconRepeat
	IconSpeaker
	IconHome
	IconHeart
	IconHeartOutline
	// A clock face (🕒), and an equalizer's three bars (▁▃▅: something
	// playing).
	IconClock
	IconEqualizer
	// A library: two books standing and one leaning (a shelf of saved
	// things).
	IconLibrary
	// Repeat one: the repeat arrows (↻) around a small 1, for repeating a
	// single item.
	IconRepeatOne
	// IDE shapes: a terminal prompt (>_ in a window), a window with a bottom
	// panel, and windows with a left or right sidebar (toolbar toggles for
	// panes).
	IconTerminal
	IconPanelBottom
	IconSidebarLeft
	IconSidebarRight
	// A four-point sparkle (✦): an assistant or agent.
	IconSparkle
	// A line of commits with one branching off (⎇): a repository, a branch.
	IconBranch
	// An arrow turning back counter-clockwise (↺): reset to the default,
	// revert.
	IconReset
	// File-type marks, monochrome, for a file's row or tab; IconFile stays
	// the mark of any other file. IconMarkdown is M↓ in a box; IconGo,
	// IconJavaScript, IconTypeScript, IconPython and IconRust are the
	// monograms GO, JS, TS, PY and RS.
	IconMarkdown
	IconGo
	IconJavaScript
	IconTypeScript
	IconPython
	IconRust
	IconBraces      // { }: JSON and other data
	IconSliders     // three sliders: configuration
	IconImage       // a framed landscape
	IconContainers  // stacked containers on a hull: a container recipe
	IconHammer      // a build recipe
	IconCertificate // a page with a seal: a license, a lock or checksum file
	IconBook        // an open book: a README
	IconGit         // a branch in a diamond: git's own files
	IconText        // a page of lines
	// IconOutline is a short indented list: a document's outline, or a
	// file's definitions.
	IconOutline
	// IconAsterisk is an eight-pointed asterisk (✻): an assistant or agent,
	// beside IconSparkle's four points.
	IconAsterisk
	// IconLightBulb is a light bulb: a hint, a suggestion, a quick fix.
	IconLightBulb
	// IconReplaceAll is two lines of text with an arrow down from them to
	// a bar: replace every match.
	IconReplaceAll
	// IconHexagon is a hexagon's outline: a mark with no direction (an
	// agent's, beside a row's actions).
	IconHexagon
	// IconPuzzle is a puzzle piece with a knob on top and one at the right:
	// an extension or plugin.
	IconPuzzle
	// IconFolders is two folders, one behind the other: a group of
	// folders (a workspace).
	IconFolders
	// IconFolderClosed and IconFolderOpen are a filled folder, shut and
	// with its front leaning out: a tree's folders, told at a glance from
	// the outlined marks of its files.
	IconFolderClosed
	IconFolderOpen
	// More file-type marks, after IconText's. IconVue is a V within a V,
	// IconReact three orbits around a dot (JSX); IconSvelte, IconAstro,
	// IconKotlin, IconC, IconCPP, IconCSharp, IconPHP and IconSwift are the
	// letters S, A, K, C, C+, C#, PH and SW.
	IconVue
	IconSvelte
	IconAstro
	IconReact
	IconCode     // </>: markup, or source code of no kind above
	IconHash     // #: a style sheet
	IconDatabase // a cylinder: SQL, a database file
	IconCup      // a steaming cup: Java
	IconKotlin
	IconC
	IconCPP
	IconCSharp
	IconGem // a cut stone: Ruby
	IconPHP
	IconSwift
	IconLock  // a padlock: a lock file
	IconKey   // a key: secrets, an environment file
	IconFont  // Aa: a font
	IconFlask // a flask: a test
	// A tree's actions: two chevrons pointing apart (open what is in it)
	// and at each other (fold it all), and a ring with four marks around it
	// (find the open file).
	IconExpandAll
	IconCollapseAll
	IconTarget
)

// Icon is a small symbol with a terminal spelling: the terminal shows Text
// in Style, and a GUI draws the named shape in Style's color within the same
// columns, so rows line up in both. Unknown names draw Text.
type Icon struct {
	NodeBase
	Name  IconName
	Text  string
	Style TextStyle
	// Animate moves the shape in a GUI (an equalizer's bars play); the
	// terminal shows it still.
	Animate bool
}

func (i Icon) Size() (Size, Size) { return i.label().Size() }

func (i Icon) Render(r Rect) string { return i.label().Render(r) }

func (i Icon) label() Label { return Label{NodeBase: i.NodeBase, Text: i.Text, Style: i.Style} }
