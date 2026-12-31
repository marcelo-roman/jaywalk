package gui

const (
	idNotify = "notifications"
	idTerms  = "terms"
	idStar   = "star"
	idRate   = "rate"
	idHelp   = "contribute"
	idLater  = "invite later"
)

func (v *view) drawPrivacy(c *canvas, b box) box {
	w, s := v.words, v.status
	open := func(id, glyph, title, detail string) card {
		width, draw := v.button(push{ID: id, Name: w.OpenIt + ": " + title, Label: w.OpenIt}, c)
		return card{Glyph: glyph, Title: title, Detail: detail, Width: width, Draw: draw}
	}
	b = v.drawSection(c, b, w.Permissions)
	switch s.Administrator {
	case Asks:
		width, draw := v.button(push{ID: idAdministrator, Name: w.Allow + ": " + w.QuickAdministrator, Label: w.Allow}, c)
		b = v.drawCards(c, b, card{Glyph: glyphShield, Title: w.QuickAdministrator, Detail: w.OfferHint, Width: width, Draw: draw})
	case Allowed:
		b = v.drawCards(c, b, card{Glyph: glyphShield, Title: w.QuickAdministrator, Detail: w.AdministratorAllowed})
	}
	b = v.drawCards(c, b, func() card {
		k := v.toPage(diagnosisPage, w.CheckIt, "")
		width, draw := v.button(push{ID: k.ID, Name: w.CheckIt + ": " + w.Firewall, Label: w.CheckIt}, c)
		return card{Glyph: glyphLock, Title: w.Firewall, Detail: w.FirewallDetail, Width: width, Draw: draw}
	}())

	b = v.drawSection(c, b, w.Notifications)
	b = v.drawCards(c, b, v.toggle(idNotify, glyphBell, w.Notify, w.NotifyDetail, v.state.Notifies, c))

	b = v.drawSection(c, b, w.YourData)
	if s.CanCount {
		b = v.drawCards(c, b, v.toggle(idStatistics, glyphChart, w.Statistics, w.StatisticsDetail, v.counts(), c))
	}
	b = v.drawCards(c, b, open(idReport, glyphReport, w.ReportProblem, w.ReportDetail), open(idFolder, glyphFolder, w.Folder, w.StaysHere))

	b = v.drawSection(c, b, w.Documents)
	return v.drawCards(c, b,
		open(idPrivacy, glyphShield, w.PrivacyPolicy, w.PrivacyDetail),
		open(idTerms, glyphFile, w.Terms, w.TermsDetail),
		open(idLicense, glyphLicense, w.License, "© 2026 Marcelo Roman"),
	)
}

func (v *view) rating(c *canvas) card {
	w := v.words
	star := part(v.button(push{ID: idStar, Name: w.StarIt, Glyph: glyphStar, Label: w.StarIt}, c))
	if !v.facts.Packaged {
		return card{Glyph: glyphStar, Title: w.LikeIt, Detail: w.LikeItDetail, Width: star.width, Draw: star.draw}
	}
	width, draw := v.row(star, part(v.button(push{ID: idRate, Name: w.RateIt, Glyph: glyphStore, Label: w.RateIt, Primary: true}, c)))
	return card{Glyph: glyphStar, Title: w.LikeIt, Detail: w.LikeItDetail, Width: width, Draw: draw}
}

func (v *view) invitation() *island {
	w := v.words
	i := &island{glyph: glyphStar, tone: amber, title: w.LikeIt, facts: []fact{{"", w.InviteDetail}}, buttons: []push{{ID: idLater, Name: w.NotNow, Label: w.NotNow}}}
	star := push{ID: idStar, Name: w.StarIt, Glyph: glyphStar, Label: w.StarIt}
	if v.facts.Packaged {
		i.buttons = append(i.buttons, star, push{ID: idRate, Name: w.RateIt, Glyph: glyphStore, Label: w.RateIt, Primary: true})
		return i
	}
	star.Primary = true
	i.buttons = append(i.buttons, push{ID: idHelp, Name: w.Contribute, Glyph: glyphCode, Label: w.Contribute}, star)
	return i
}
