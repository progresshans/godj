package articleapp_test

import (
	"testing"

	"github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/orm"
)

func TestArticleTitleReportPreservesOriginal(t *testing.T) {
	ctx, backend, repository := openArticleRepository(t, "article-title-report")
	const original = "  Go 한  "
	article, err := models.ArticleObjects.Create(ctx, backend, models.NewArticleCreate(original))
	if err != nil {
		t.Fatal(err)
	}
	title := orm.Text(orm.F(models.ArticleFields.Title)).Trim()
	source := models.ArticleObjects.Using(backend).Filter(models.ArticleFields.ID.Exact(article.ID))
	type titleSummary struct {
		key    orm.Optional[string]
		length orm.Optional[int64]
	}
	rows, err := orm.SelectInto(ctx, source, orm.Project2(title.Lower(), title.Length(),
		func(key orm.Optional[string], length orm.Optional[int64]) titleSummary {
			return titleSummary{key, length}
		}))
	if err != nil || len(rows) != 1 {
		t.Fatalf("title report: %v, %v", rows, err)
	}
	key, hasKey := rows[0].key.Get()
	width, hasWidth := rows[0].length.Get()
	if !hasKey || !hasWidth || key != "go 한" || width != 4 {
		t.Fatalf("derived title %q, length %d", key, width)
	}
	stored, found, err := repository.Get(ctx, article.ID)
	if err != nil || !found || stored.Title != original {
		t.Fatalf("stored title %q, found %t: %v", stored.Title, found, err)
	}
}

func TestArticleSearchReturnsTitleExcerpts(t *testing.T) {
	ctx, backend, repository := openArticleRepository(t, "article-title-excerpts")
	const original = "  Go 한글 가이드  "
	match, err := models.ArticleObjects.Create(ctx, backend, models.NewArticleCreate(original))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := models.ArticleObjects.Create(ctx, backend, models.NewArticleCreate("Go guide")); err != nil {
		t.Fatal(err)
	}
	fields := models.ArticleFields
	title := orm.Text(orm.F(fields.Title)).Trim()
	position := title.StrIndex(orm.Value[models.Article]("한"))
	excerpt := title.Substr(position, orm.Value[models.Article](int64(2)))
	label := orm.Text(orm.Value[models.Article]("[")).Concat(excerpt, orm.Value[models.Article]("]"))
	rows, err := orm.SelectInto(ctx, models.ArticleObjects.Using(backend).Filter(position.GreaterThan(0)),
		orm.Project2(fields.ID, label, func(id int64, text orm.Optional[string]) string {
			value, _ := text.Get()
			if id != match.ID {
				t.Fatalf("unexpected article %d", id)
			}
			return value
		}))
	if err != nil || len(rows) != 1 || rows[0] != "[한글]" {
		t.Fatalf("title excerpts = %v, %v", rows, err)
	}
	stored, found, err := repository.Get(ctx, match.ID)
	if err != nil || !found || stored.Title != original {
		t.Fatalf("stored title %q, found %t: %v", stored.Title, found, err)
	}
}
