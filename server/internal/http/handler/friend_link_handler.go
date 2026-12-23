package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/copier"

	"github.com/grtsinry43/grtblog-v2/server/internal/app/friendlink"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/sysconfig"
	"github.com/grtsinry43/grtblog-v2/server/internal/domain/social"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/contract"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/turnstile"
)

type FriendLinkHandler struct {
	svc       *friendlink.Service
	sysCfg    *sysconfig.Service
	turnstile *turnstile.Client
}

func NewFriendLinkHandler(svc *friendlink.Service, sysCfg *sysconfig.Service, turnstileClient *turnstile.Client) *FriendLinkHandler {
	return &FriendLinkHandler{svc: svc, sysCfg: sysCfg, turnstile: turnstileClient}
}

func (h *FriendLinkHandler) verifyTurnstile(c *fiber.Ctx, token string) error {
	if h.turnstile == nil || h.sysCfg == nil {
		return nil
	}
	settings, err := h.sysCfg.Turnstile(c.Context())
	if err != nil {
		if errors.Is(err, turnstile.ErrMissingSecret) {
			return response.NewBizErrorWithMsg(response.ServerError, "人机校验未配置，请联系管理员")
		}
		return response.NewBizErrorWithMsg(response.ServerError, "获取系统配置失败")
	}
	if !settings.Enabled {
		return nil
	}
	if err := h.turnstile.Verify(c.Context(), token, c.IP(), settings); err != nil {
		if errors.Is(err, turnstile.ErrVerificationFailed) {
			return response.NewBizErrorWithMsg(response.ParamsError, "人机校验未通过")
		}
		if errors.Is(err, turnstile.ErrMissingSecret) {
			return response.NewBizErrorWithMsg(response.ServerError, "人机校验未配置，请联系管理员")
		}
		return response.NewBizErrorWithMsg(response.ServerError, "人机校验失败，请稍后重试")
	}
	return nil
}

// SubmitApplication godoc
// @Summary 提交或更新友链申请
// @Tags FriendLink
// @Accept json
// @Produce json
// @Param request body contract.FriendLinkApplicationReq true "友链申请"
// @Success 200 {object} contract.FriendLinkApplicationRespEnvelope
// @Router /friend-links/applications [post]
func (h *FriendLinkHandler) SubmitApplication(c *fiber.Ctx) error {
	if h.sysCfg != nil {
		if v, err := h.sysCfg.GetConfigValue(c.Context(), "friendlink.apply.enabled"); err == nil && v == "false" {
			return response.NewBizErrorWithMsg(response.Unauthorized, "友链申请功能已关闭")
		}
	}

	var req contract.FriendLinkApplicationReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if req.URL == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "友链 URL 不能为空")
	}
	if err := h.verifyTurnstile(c, req.TurnstileToken); err != nil {
		return err
	}
	var cmd friendlink.SubmitCmd
	if err := copier.Copy(&cmd, req); err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "请求体映射失败")
	}
	cmd.UserID = nil
	result, err := h.svc.Submit(c.Context(), cmd)
	if err != nil {
		if errors.Is(err, social.ErrFriendLinkApplicationBlocked) {
			return response.NewBizErrorWithMsg(response.Unauthorized, "该站点已被封禁，无法提交申请")
		}
		return err
	}
	msg := "友链申请已提交成功，我们会尽快审核"
	if !result.Created {
		msg = "你之前的友链申请已更新，感谢耐心等待"
	}
	Audit(c, "friend-link.submit", map[string]any{"url": req.URL, "name": req.Name, "created": result.Created})
	return response.SuccessWithMessage(c, contract.ToFriendLinkApplicationResp(result.Application), msg)
}
