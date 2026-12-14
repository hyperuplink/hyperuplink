package health

import (
	"context"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/config"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
)

type Issue struct {
	LegendKey  string `json:"legend_key"`
	TextKey    string `json:"text_key"`
	FixClass   string `json:"fix_class"`
	FixRouteID string `json:"fix_route_id"`
}

func Issues(ctx context.Context, rt *runtime.Runtime) (issues []Issue, err error) {
	targets, err := rt.Config().Targets()
	if err != nil {
		return nil, err
	}

	if issue, found := checkXMPPInsecureSkipVerify(ctx, rt, targets); found {
		issues = append(issues, issue)
	}
	if unreadable, uerr := logicotp.Unreadable(ctx, rt); uerr != nil {
		return nil, uerr
	} else if len(unreadable) > 0 {
		issues = append(issues, Issue{
			LegendKey:  "health_otp_secrets_unreadable",
			TextKey:    "health_otp_secrets_unreadable_text",
			FixClass:   "warn",
			FixRouteID: "AdminUsers",
		})
	}
	if !rt.IsDevelopmentMode() && !logicotp.KeyConfigured(rt) {
		issues = append(issues, Issue{
			LegendKey: "health_otp_key_missing",
			TextKey:   "health_otp_key_missing_text",
			FixClass:  "warn",
		})
	}

	return issues, nil
}

func checkXMPPInsecureSkipVerify(
	ctx context.Context,
	rt *runtime.Runtime,
	targets config.Targets,
) (issue Issue, found bool) {
	if rt.IsDevelopmentMode() {
		return issue, false
	}

	for _, target := range targets {
		if target.Type != config.TargetTypeXMPP {
			continue
		}
		if !target.XMPP.InsecureSkipVerify {
			continue
		}

		return Issue{
			LegendKey:  "health_xmpp_insecure_skip_verify",
			TextKey:    "health_xmpp_insecure_skip_verify_text",
			FixClass:   "warn",
			FixRouteID: "AdminCommsXmpp",
		}, true
	}

	return issue, false
}
