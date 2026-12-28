package main

import (
	"fmt"
	"strconv"
	"strings"

	"gw2cli/internal/inventory"
	"gw2cli/internal/ui"
	"gw2cli/pkg/gw2api"
)

const unauthenticatedCommands = "exchange, tp price, daily bosses, daily fractals, cache update, cache find, achievements update-cache"

type app struct {
	apiKey  string
	client  *gw2api.Client
	service *inventory.Service
}

func (a *app) requireAPIKey() error {
	if a.apiKey != "" {
		return nil
	}
	return fmt.Errorf("GW2_API_KEY is not set; authenticated subcommands require an API key from https://account.arena.net/applications; unauthenticated subcommands: %s", unauthenticatedCommands)
}

func (a *app) runAccount(_ []string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}

	fmt.Println("Fetching account summary...")
	acc, err := a.service.GetAccountSummary()
	if err != nil {
		return err
	}
	ui.PrintAccountSummary(acc)
	return nil
}

func (a *app) runSearch(args []string, itemType, character string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}
	if err := a.service.CheckCacheStatus(); err != nil {
		fmt.Printf("warning: %v\n", err)
	}

	fmt.Println("Fetching account data...")
	allItems, err := a.service.FetchAll()
	if err != nil {
		return err
	}
	results := inventory.Search(allItems, inventory.FilterCriteria{
		SearchTerm: strings.Join(args, " "),
		Type:       itemType,
		Character:  character,
	})
	ui.PrintResults(results)
	return nil
}

func (a *app) runList(args []string) error {
	if len(args) < 1 {
		ui.PrintListHelp()
		return nil
	}

	if err := a.requireAPIKey(); err != nil {
		return err
	}

	switch args[0] {
	case "types":
		fmt.Println("Fetching account data...")
		allItems, err := a.service.FetchAll()
		if err != nil {
			return err
		}
		ui.PrintTypes(inventory.GetUniqueTypes(allItems))
	case "characters":
		fmt.Println("Fetching characters...")
		chars, err := a.service.GetCharacterList()
		if err != nil {
			return err
		}
		ui.PrintCharacters(chars)
	case "account":
		fmt.Println("Fetching account summary...")
		acc, err := a.service.GetAccountSummary()
		if err != nil {
			return err
		}
		ui.PrintAccountSummary(acc)
	default:
		ui.PrintListHelp()
	}
	return nil
}

func (a *app) runWallet(args []string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}

	term := strings.Join(args, " ")

	fmt.Println("Fetching wallet...")
	wallet, err := a.service.GetWallet()
	if err != nil {
		return err
	}
	if term != "" {
		wallet = inventory.FilterWallet(wallet, term)
		if len(wallet) == 0 {
			fmt.Printf("No wallet currencies found matching %q.\n", term)
			return nil
		}
	}
	ui.PrintWallet(wallet)
	return nil
}

func (a *app) runTP(args []string) error {
	if len(args) < 1 {
		ui.PrintTPHelp()
		return nil
	}

	switch args[0] {
	case "delivery":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		delivery, err := a.service.GetDelivery()
		if err != nil {
			return err
		}
		ui.PrintTPDelivery(delivery)
	case "orders":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		buys, sells, err := a.service.GetTransactions(true)
		if err != nil {
			return err
		}
		ui.PrintTPTransactions(buys, sells, true)
	case "history":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		buys, sells, err := a.service.GetTransactions(false)
		if err != nil {
			return err
		}
		ui.PrintTPTransactions(buys, sells, false)
	case "price":
		if len(args) < 2 {
			return fmt.Errorf("usage: tp price <item name or ID>")
		}
		prices, err := a.service.GetPrices(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		ui.PrintTPPrice(prices)
	default:
		ui.PrintTPHelp()
	}
	return nil
}

func (a *app) runLegendary(args []string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}
	if err := a.service.CheckCacheStatus(); err != nil {
		return err
	}

	fmt.Println("Fetching legendary armory...")
	items, err := a.service.GetLegendaryArmory(strings.Join(args, " "))
	if err != nil {
		return err
	}
	ui.PrintLegendaryArmory(items)
	return nil
}

func (a *app) runRecipes(args []string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}
	if err := a.service.CheckCacheStatus(); err != nil {
		return err
	}

	if len(args) == 0 {
		fmt.Println("Fetching recipes...")
		recipes, err := a.service.GetUnlockedRecipes("")
		if err != nil {
			return err
		}
		ui.PrintRecipes(recipes)
		return nil
	}

	switch args[0] {
	case "find":
		if len(args) < 2 {
			return fmt.Errorf("usage: recipes find <term>")
		}
		fmt.Println("Searching recipes...")
		recipes, err := a.service.GetUnlockedRecipes(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		ui.PrintRecipes(recipes)
	case "ingredient":
		if len(args) < 2 {
			return fmt.Errorf("usage: recipes ingredient <term>")
		}
		fmt.Println("Searching recipes by ingredient...")
		recipes, err := a.service.SearchRecipesByIngredient(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		ui.PrintRecipeIngredientResults(recipes)
	default:
		ui.PrintRecipesHelp()
	}
	return nil
}

func (a *app) runCollection(args []string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}

	if len(args) == 0 {
		fmt.Println("Fetching collection summary...")
		summary, err := a.service.GetCollectionSummary()
		if err != nil {
			return err
		}
		ui.PrintCollectionSummary(summary)
		return nil
	}

	sub := args[0]
	filter := strings.Join(args[1:], " ")

	fmt.Printf("Fetching %s...\n", sub)
	var items []inventory.CollectionItem
	var err error
	switch sub {
	case "skins":
		items, err = a.service.GetCollectionSkins(filter)
	case "dyes":
		items, err = a.service.GetCollectionDyes(filter)
	case "minis":
		items, err = a.service.GetCollectionMinis(filter)
	case "mounts":
		items, err = a.service.GetCollectionMounts(filter)
	case "outfits":
		items, err = a.service.GetCollectionOutfits(filter)
	case "novelties":
		items, err = a.service.GetCollectionNovelties(filter)
	case "finishers":
		items, err = a.service.GetCollectionFinishers(filter)
	default:
		ui.PrintCollectionHelp()
		return nil
	}
	if err != nil {
		return err
	}
	ui.PrintCollectionItems(items, sub)
	return nil
}

func (a *app) runDaily(args []string) error {
	if len(args) == 0 {
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		fmt.Println("Fetching daily status...")
		bosses, err := a.service.GetDailyBosses()
		if err != nil {
			return err
		}
		dungeons, err := a.service.GetDailyDungeons()
		if err != nil {
			return err
		}
		ui.PrintDailyStatus(bosses, dungeons)

		fractals, err := a.service.GetDailyFractals()
		if err != nil {
			return err
		}
		ui.PrintFractalDailies(fractals)

		wv, err := a.service.GetDailyWizardsVault()
		if err != nil {
			return err
		}
		ui.PrintWizardsVault(wv, "Daily")
		return nil
	}

	switch args[0] {
	case "fractals":
		fractals, err := a.service.GetDailyFractals()
		if err != nil {
			return err
		}
		ui.PrintFractalDailies(fractals)
	case "bosses":
		bosses, err := a.dailyBosses()
		if err != nil {
			return err
		}
		ui.PrintDailyStatus(bosses, nil)
	case "wizardsvault":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		wv, err := a.service.GetDailyWizardsVault()
		if err != nil {
			return err
		}
		ui.PrintWizardsVault(wv, "Daily")
	default:
		ui.PrintDailyHelp()
	}
	return nil
}

func (a *app) dailyBosses() ([]inventory.DailyStatus, error) {
	if a.apiKey == "" {
		return a.service.GetWorldBossList()
	}
	return a.service.GetDailyBosses()
}

func (a *app) runWeekly(_ []string) error {
	if err := a.requireAPIKey(); err != nil {
		return err
	}

	fmt.Println("Fetching weekly status...")
	raids, err := a.service.GetWeeklyRaids()
	if err != nil {
		return err
	}
	ui.PrintRaidStatus(raids)

	wv, err := a.service.GetWeeklyWizardsVault()
	if err != nil {
		return err
	}
	ui.PrintWizardsVault(wv, "Weekly")
	return nil
}

func (a *app) runAchievements(args []string, status string) error {
	if len(args) == 0 {
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		if err := a.service.CheckAchievementCacheStatus(); err != nil {
			return err
		}
		fmt.Println("Fetching achievement summary...")
		summaries, err := a.service.GetAchievementSummary()
		if err != nil {
			return err
		}
		ui.PrintAchievementSummary(summaries)
		return nil
	}

	switch args[0] {
	case "update-cache":
		return a.service.EnsureAchievementCache(true)
	case "all":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		if err := a.service.CheckAchievementCacheStatus(); err != nil {
			return err
		}
		fmt.Println("Fetching all achievements...")
		results, err := a.service.GetAllAchievements(status)
		if err != nil {
			return err
		}
		ui.PrintAchievementTable(results)
	case "find":
		if len(args) < 2 {
			return fmt.Errorf("usage: achievements find <term>")
		}
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		if err := a.service.CheckAchievementCacheStatus(); err != nil {
			return err
		}
		fmt.Println("Searching achievements...")
		results, err := a.service.FindAchievements(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		ui.PrintAchievementProgress(results)
	case "masteries":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		fmt.Println("Fetching mastery summary...")
		summary, err := a.service.GetMasterySummary()
		if err != nil {
			return err
		}
		ui.PrintMasterySummary(summary)
	case "convergences", "raids", "fractals", "strikes", "pvp", "wvw":
		if err := a.requireAPIKey(); err != nil {
			return err
		}
		if err := a.service.CheckAchievementCacheStatus(); err != nil {
			return err
		}
		category := args[0]
		fmt.Printf("Fetching %s achievements...\n", category)
		results, err := a.service.GetCategoryAchievements(category)
		if err != nil {
			return err
		}
		ui.PrintAchievementProgress(results)
	default:
		ui.PrintAchievementHelp()
	}
	return nil
}

func (a *app) runExchange(args []string) error {
	if len(args) == 0 {
		g2c, err := a.service.GetExchangeRate(100, true)
		if err != nil {
			return err
		}
		c2g, err := a.service.GetExchangeRate(1000000, false)
		if err != nil {
			return err
		}
		ui.PrintExchangeRate(g2c, c2g)
		return nil
	}

	if len(args) < 2 {
		ui.PrintExchangeHelp()
		return nil
	}

	amount, err := strconv.Atoi(args[1])
	if err != nil || amount <= 0 {
		return fmt.Errorf("amount must be a positive integer")
	}

	switch args[0] {
	case "gems":
		rate, err := a.service.GetExchangeRate(amount, true)
		if err != nil {
			return err
		}
		ui.PrintExchangeRateSingle(rate, true)
	case "coins":
		rate, err := a.service.GetExchangeRate(amount, false)
		if err != nil {
			return err
		}
		ui.PrintExchangeRateSingle(rate, false)
	default:
		ui.PrintExchangeHelp()
	}
	return nil
}

func (a *app) runCache(args []string) error {
	if len(args) < 1 {
		ui.PrintCacheHelp()
		return nil
	}

	switch args[0] {
	case "update":
		return a.service.EnsureCache(true)
	case "find":
		if len(args) < 2 {
			return fmt.Errorf("usage: cache find <term>")
		}
		matches, err := a.service.FindInCache(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		ui.PrintCacheResults(matches)
	default:
		ui.PrintCacheHelp()
	}
	return nil
}
