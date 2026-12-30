package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/yuranqiu/cfpctl/internal/model"
	"github.com/yuranqiu/cfpctl/internal/store"
	"github.com/yuranqiu/cfpctl/internal/ui"
)

var showCmd = &cobra.Command{
	Use:   "show <conference>",
	Short: "Show detailed information about a conference",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New()
		if err != nil {
			return fmt.Errorf("loading data: %w", err)
		}

		conf := s.GetBySlug(args[0])
		if conf == nil {
			return fmt.Errorf("conference not found: %s\nUse 'cfpctl search %s' to find the correct slug", args[0], args[0])
		}

		year, _ := cmd.Flags().GetInt("year")
		now := time.Now()

		if cmd.Flags().Changed("year") && (year < 1 || year > 9999) {
			return fmt.Errorf("invalid year")
		}
		if year > 0 {
			printConferenceDetailByYear(conf, year)
		} else {
			printConferenceDetail(conf, now)
		}
		return nil
	},
}

func init() {
	showCmd.Flags().Int("year", 0, "Filter by edition year, or submission year for unnamed editions")
	rootCmd.AddCommand(showCmd)
}

func printConferenceDetail(c *model.Conference, now time.Time) {
	sep := strings.Repeat("─", 50)

	fmt.Println()
	fmt.Println(ui.TitleStyle.Render(strings.ToUpper(c.Name)))
	fmt.Println(ui.DimStyle.Render(sep))
	fmt.Println()

	if c.Rank.CCF != "" {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("CCF:"), ui.StyleCCF(c.Rank.CCF))
	}
	if c.Rank.CORE != "" {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("CORE:"), ui.HeaderStyle.Render(c.Rank.CORE))
	}
	fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Field:"), joinFields(c.Fields))
	if c.Location != "" && c.Location != "TBD" {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Location:"), c.Location)
	}
	if c.AcceptRate != "" {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Acceptance:"), ui.HeaderStyle.Render(c.AcceptRate))
	}
	if c.RollingReview != nil {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Submission:"), ui.SoonStyle.Render(fmt.Sprintf("🔄 %s", c.RollingReview.Name)))
		if c.RollingReview.URL != "" {
			fmt.Printf("  %-12s %s\n", "", ui.LinkStyle.Render(c.RollingReview.URL))
		}
		if len(c.RollingReview.CommitmentWindows) > 0 {
			// Show next upcoming commitment windows
			nextWindows := []string{}
			for _, w := range c.RollingReview.CommitmentWindows {
				t, err := time.Parse("2006-01-02", w)
				if err == nil && t.Format("2006-01-02") >= now.In(model.AoE).Format("2006-01-02") {
					nextWindows = append(nextWindows, w)
				}
			}
			if len(nextWindows) > 0 {
				show := nextWindows
				if len(show) > 3 {
					show = show[:3]
				}
				fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Commit by:"), strings.Join(show, ", "))
				if len(nextWindows) > 3 {
					fmt.Printf("  %-12s %s\n", "", ui.DimStyle.Render(fmt.Sprintf("(+%d more)", len(nextWindows)-3)))
				}
			}
		}
		if c.RollingReview.Note != "" {
			fmt.Printf("  %-12s %s\n", "", ui.DimStyle.Render(c.RollingReview.Note))
		}
	}
	if c.Verified {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Status:"), ui.CheckStyle.Render("✓ Verified against official CFP"))
	} else {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Status:"), ui.SoonStyle.Render("⚠ Unverified — confirm at conference website"))
	}
	fmt.Println()

	fmt.Println(ui.SectionHeader("Submission Cycles"))
	fmt.Println()

	nextDL := c.NextDeadline(now)

	for _, cyc := range c.Cycles {
		pc, err := model.ParseCycle(cyc)
		if err != nil || len(pc.Tracks) == 0 {
			continue
		}

		cycleName := pc.Name
		if cycleName == "" {
			cycleName = "Default"
		}

		hasMultipleTracks := len(pc.Tracks) > 1 || (len(pc.Tracks) == 1 && pc.Tracks[0].Name != "")

		if hasMultipleTracks {
			fmt.Println(ui.HeaderStyle.Render(fmt.Sprintf("  ▸ %s", cycleName)))
			for _, t := range pc.Tracks {
				isNext := nextDL != nil && t.Deadline.Equal(nextDL.Deadline)
				trackLabel := t.Name
				if trackLabel == "" {
					trackLabel = "Main"
				}
				if isNext {
					fmt.Println(ui.UrgentStyle.Render(fmt.Sprintf("    └─ %s ← NEXT", trackLabel)))
				} else {
					fmt.Println(ui.DimStyle.Render(fmt.Sprintf("    └─ %s", trackLabel)))
				}
				printTrackTimes(t, now, isNext)
			}
		} else {
			// Single unnamed track — display as before
			t := pc.Tracks[0]
			isNext := nextDL != nil && t.Deadline.Equal(nextDL.Deadline)
			label := cycleName
			if isNext {
				label = fmt.Sprintf("%s ← NEXT", cycleName)
				fmt.Println(ui.UrgentStyle.Render(fmt.Sprintf("  ▸ %s", label)))
			} else {
				fmt.Println(ui.HeaderStyle.Render(fmt.Sprintf("  ▸ %s", label)))
			}
			printTrackTimes(t, now, isNext)
		}
		fmt.Println()
	}

	if c.Homepage != "" || c.CFP != "" {
		fmt.Println(ui.SectionHeader("Links"))
		fmt.Println()
		if c.Homepage != "" {
			fmt.Printf("  🏠 %s\n", ui.LinkStyle.Render(c.Homepage))
		}
		if c.CFP != "" {
			fmt.Printf("  📄 %s\n", ui.LinkStyle.Render(c.CFP))
		}
		fmt.Println()
	}
}

func printTrackTimes(t model.ParsedTrack, now time.Time, isNext bool) {
	if t.Abstract != nil {
		fmt.Printf("      %-14s %s\n",
			ui.MutedStyle.Render("Abstract"),
			t.Abstract.Format(time.RFC3339))
	}

	deadlineStr := t.Deadline.Format(time.RFC3339)
	if isNext {
		remaining := t.Deadline.Sub(now)
		deadlineStr = fmt.Sprintf("%s  (%s)", t.Deadline.Format(time.RFC3339), model.FormatDuration(remaining))
		fmt.Printf("      %-14s %s\n",
			ui.MutedStyle.Render("Submission"),
			ui.UrgentStyle.Render(deadlineStr))
	} else {
		fmt.Printf("      %-14s %s\n",
			ui.MutedStyle.Render("Submission"),
			deadlineStr)
	}

	if t.Notification != nil {
		fmt.Printf("      %-14s %s\n",
			ui.MutedStyle.Render("Notification"),
			t.Notification.Format("2006-01-02"))
	}
}

// printConferenceDetailByYear shows only cycles matching the specified year.
func printConferenceDetailByYear(c *model.Conference, year int) {
	sep := strings.Repeat("─", 50)

	fmt.Println()
	fmt.Println(ui.TitleStyle.Render(fmt.Sprintf("%s %d", strings.ToUpper(c.Name), year)))
	fmt.Println(ui.DimStyle.Render(sep))
	fmt.Println()

	if c.Rank.CCF != "" {
		fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("CCF:"), ui.StyleCCF(c.Rank.CCF))
	}
	fmt.Printf("  %-12s %s\n", ui.MutedStyle.Render("Field:"), joinFields(c.Fields))
	fmt.Println()

	found := false
	for _, cyc := range c.Cycles {
		pc, err := model.ParseCycle(cyc)
		if err != nil || len(pc.Tracks) == 0 {
			continue
		}

		pc.Tracks = tracksByYear(pc, year)
		if len(pc.Tracks) == 0 {
			continue
		}

		found = true
		cycleName := pc.Name
		if cycleName == "" {
			cycleName = "Default"
		}

		hasMultipleTracks := len(pc.Tracks) > 1 || (len(pc.Tracks) == 1 && pc.Tracks[0].Name != "")

		if hasMultipleTracks {
			fmt.Println(ui.HeaderStyle.Render(fmt.Sprintf("  ▸ %s", cycleName)))
			for _, t := range pc.Tracks {
				trackLabel := t.Name
				if trackLabel == "" {
					trackLabel = "Main"
				}
				fmt.Println(ui.DimStyle.Render(fmt.Sprintf("    └─ %s", trackLabel)))
				printTrackTimes(t, time.Time{}, false)
			}
		} else {
			fmt.Println(ui.HeaderStyle.Render(fmt.Sprintf("  ▸ %s", cycleName)))
			printTrackTimes(pc.Tracks[0], time.Time{}, false)
		}
		fmt.Println()
	}

	if !found {
		fmt.Println(ui.SoonStyle.Render(fmt.Sprintf("  ⚠ No data found for year %d", year)))
		fmt.Println(ui.DimStyle.Render("  Available years:"))
		yearsSeen := make(map[int]bool)
		for _, cyc := range c.Cycles {
			pc, err := model.ParseCycle(cyc)
			if err != nil || len(pc.Tracks) == 0 {
				continue
			}
			for _, t := range pc.Tracks {
				y := editionYear(pc.Name, t.Deadline)
				if !yearsSeen[y] {
					yearsSeen[y] = true
					fmt.Printf("    - %d\n", y)
				}
			}
		}
		fmt.Println()
	}
}

var editionPattern = regexp.MustCompile("\\b(?:19|20)\\d{2}\\b")

func editionYear(name string, deadline time.Time) int {
	if year := editionPattern.FindString(name); year != "" {
		n, _ := strconv.Atoi(year)
		return n
	}
	return deadline.Year()
}

func tracksByYear(cycle model.ParsedCycle, year int) []model.ParsedTrack {
	var matches []model.ParsedTrack
	for _, track := range cycle.Tracks {
		if editionYear(cycle.Name, track.Deadline) == year {
			matches = append(matches, track)
		}
	}
	return matches
}
