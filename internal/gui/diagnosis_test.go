package gui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/pair"
)

func scanned(v *view) *view {
	v.status.Scan = Scan{At: time.Now(), System: "Windows 11", Address: "192.168.100.100", Firewall: WallOpen, Found: v.status.Found}
	return v
}

func keysOf(v *view) string {
	var out []string
	for _, f := range v.findings() {
		out = append(out, f.key)
	}
	return strings.Join(out, ",")
}

func TestTheDiagnosisSaysWhatIsWrong(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(v *view)
		want   string
	}{
		"no network":       {func(v *view) { v.status.Scan.Address = "" }, "no network"},
		"no rule":          {func(v *view) { v.status.Scan.Firewall = WallClosed }, "no firewall rule"},
		"blocked":          {func(v *view) { v.status.Scan.Firewall = WallBlocked }, "blocked by the firewall"},
		"another version":  {func(v *view) { v.status.Machines[0].Version = "v0.9.0" }, "machine with another version"},
		"another server":   {func(v *view) { v.status.Others = []string{"tv"} }, "other servers"},
		"a game":           {func(v *view) { v.status.Scan.Held = true }, "pointer held"},
		"no administrator": {func(v *view) { v.status.Administrator = Asks }, "administrator windows not allowed"},
		"stopped":          {func(v *view) { v.status.Link = NotRunning }, "stopped"},
	} {
		v := scanned(serverView("en", 1))
		if strings.Contains(keysOf(v), c.want) {
			t.Errorf("%s: reported before it happens: %s", name, keysOf(v))
		}
		if c.change(v); !strings.Contains(keysOf(v), c.want) {
			t.Errorf("%s: got %s", name, keysOf(v))
		}
	}
}

func TestTheReportHasNoNamesOrAddresses(t *testing.T) {
	t.Parallel()
	for name, v := range views("en", 1) {
		text := scanned(v).report() + v.reportPage()
		for _, private := range []string{"media", "notebook", "office", "192.168", "study", "Users"} {
			if strings.Contains(text, private) {
				t.Errorf("%s: the report has %q:\n%s", name, private, text)
			}
		}
	}
}

func TestTheFirewallRulesAreRead(t *testing.T) {
	t.Parallel()
	const program = `C:\Users\somebody\Programs\Jaywalk\jaywalk.exe`
	allow := `v2.33|Action=Allow|Active=TRUE|Dir=In|App=c:\users\somebody\programs\jaywalk\jaywalk.exe|Name=Jaywalk|`
	for name, c := range map[string]struct {
		rules []string
		want  Wall
	}{
		"none":            {nil, WallClosed},
		"another program": {[]string{strings.ReplaceAll(allow, "jaywalk.exe", "other.exe")}, WallClosed},
		"allowed":         {[]string{allow}, WallOpen},
		"off":             {[]string{strings.ReplaceAll(allow, "TRUE", "FALSE")}, WallClosed},
		"out":             {[]string{strings.ReplaceAll(allow, "Dir=In", "Dir=Out")}, WallClosed},
		"both":            {[]string{allow, strings.ReplaceAll(allow, "Action=Allow", "Action=Block")}, WallBlocked},
	} {
		if got := wallOf(c.rules, program); got != c.want {
			t.Errorf("%s: got %d", name, got)
		}
	}
}

func TestAfterTheFirstMachineTheWindowOffersTheAdministratorWindows(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.status.Administrator, v.offering = Asks, true
	if drawn(v); v.find(idAdministrator) == nil || v.find(idRefuse) == nil || v.find(idPause) != nil {
		t.Errorf("got %+v", v.hots)
	}
}

func TestOnlyTheStoreEditionIsRatedInTheStore(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.page = aboutPage
	if drawn(v); v.find(idStar) == nil || v.find(idRate) != nil {
		t.Error("the installer edition has the wrong buttons")
	}
	v.facts.Packaged = true
	if drawn(v); v.find(idRate) == nil {
		t.Error("the Store edition cannot be rated")
	}
}

func TestTheDocumentsOfEveryLanguageExist(t *testing.T) {
	t.Parallel()
	for _, tongue := range i18n.Tongues {
		w := i18n.For(tongue.Tag)
		for _, page := range []string{w.PrivacyPage, w.TermsPage} {
			if _, err := os.Stat("../../docs/" + page); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestThereIsNoReportBeforeTheFirstScan(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.page = diagnosisPage
	if drawn(v); v.find(idCopyReport) != nil || v.find(idScan) == nil {
		t.Error("an empty report can be copied")
	}
	if drawn(scanned(v)); v.find(idCopyReport) == nil {
		t.Error("the report cannot be copied")
	}
}

func TestTheAdministratorWindowsAreOfferedOnce(t *testing.T) {
	t.Parallel()
	desk := func(names ...string) *view {
		v := serverView("en", 1)
		v.status.Administrator, v.state.Desk = Asks, layout.New()
		for i, name := range names {
			v.state.Desk.Put(name, geom.Rect{X: int32(i) * 100, W: 100, H: 100})
		}
		return v
	}
	if !desk("media", "notebook").offersAdministrator(pair.Added) {
		t.Error("the first machine does not bring the question")
	}
	if !desk("media", "media-2", "notebook").offersAdministrator(pair.Added) {
		t.Error("the second monitor counts as a machine")
	}
	if desk("media", "notebook", "study").offersAdministrator(pair.Added) {
		t.Error("the second machine brings the question again")
	}
	if !desk("media", "notebook", "study").offersAdministrator(pair.Joined) {
		t.Error("a machine that joins is not asked")
	}
	for _, already := range []Administrator{Allowed, NeverAsks} {
		v := desk("media", "notebook")
		if v.status.Administrator = already; v.offersAdministrator(pair.Joined) {
			t.Errorf("asked in the state %d", already)
		}
	}
}

func TestTheInvitationLeadsToThePlaceOfTheEdition(t *testing.T) {
	t.Parallel()
	all := views("en", 1)
	if v := drawn(all["invited"]); v.find(idStar) == nil || v.find(idHelp) == nil || v.find(idLater) == nil || v.find(idRate) != nil {
		t.Error("the installer edition has the wrong buttons")
	}
	if v := drawn(all["invited store"]); v.find(idStar) == nil || v.find(idRate) == nil || v.find(idLater) == nil {
		t.Error("the Store edition has the wrong buttons")
	}
	v := all["invited"]
	v.status.CanCount, v.state.Counts = true, nil
	if drawn(v); v.find(idLater) != nil || v.find(idShareUse) == nil {
		t.Error("the invitation does not wait for the other question")
	}
}
