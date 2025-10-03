package main

import "fmt"

type Ingredient struct {
	Name   string
	Amount string
}

type Recipe struct {
	ID          int
	Title       string
	Ingredients []Ingredient
	Category    string
	PrepTime    int
}

type RecipeBook struct {
	Recipes []Recipe
	nextID  int
}

func (rb *RecipeBook) AddRecipe(title, category string, prepTime int) {
	recipe := Recipe{
		ID:       rb.nextID,
		Title:    title,
		Category: category,
		PrepTime: prepTime,
	}
	rb.Recipes = append(rb.Recipes, recipe)
	rb.nextID++
}

func (r *Recipe) AddIngredient(name, amount string) {
	ingredient := Ingredient{
		Name:   name,
		Amount: amount,
	}
	r.Ingredients = append(r.Ingredients, ingredient)
}

func (rb *RecipeBook) FindByCategory(category string) []Recipe {
	var result []Recipe
	for _, recipe := range rb.Recipes {
		if recipe.Category == category {
			result = append(result, recipe)
		}
	}
	return result
}

func (rb *RecipeBook) FindByIngredient(ingredientName string) []Recipe {
	var result []Recipe
	for _, recipe := range rb.Recipes {
		for _, ing := range recipe.Ingredients {
			if ing.Name == ingredientName {
				result = append(result, recipe)
				break
			}
		}
	}
	return result
}

func main() {
	book := RecipeBook{}

	book.AddRecipe("Борщ", "суп", 90)
	book.AddRecipe("Омлет", "завтрак", 15)
	book.AddRecipe("Салат", "салат", 25)

	book.Recipes[0].AddIngredient("свекла", "2 шт")
	book.Recipes[0].AddIngredient("картофель", "3 шт")

	book.Recipes[1].AddIngredient("яйца", "3 шт")
	book.Recipes[1].AddIngredient("молоко", "50 мл")

	soups := book.FindByCategory("суп")
	fmt.Println("Супы:")
	for _, recipe := range soups {
		fmt.Printf("- %s\n", recipe.Title)
	}

	eggRecipes := book.FindByIngredient("яйца")
	fmt.Println("Рецепты с яйцами:")
	for _, recipe := range eggRecipes {
		fmt.Printf("- %s\n", recipe.Title)
	}
}
