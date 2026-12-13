package repositories

import (
	"xn--gckvb8fzb.com/glides/services/config"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/activity"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/apikey"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/attachment"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/category"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/forum"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/group"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/memo"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/permission"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/postevent"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/reply"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/revision"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/search"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/topic"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/user"
)

type Repositories struct {
	db         *database.Database
	Setting    *setting.Repository
	Group      *group.Repository
	User       *user.Repository
	Category   *category.Repository
	Forum      *forum.Repository
	Topic      *topic.Repository
	Reply      *reply.Repository
	Attachment *attachment.Repository
	APIKey     *apikey.Repository
	Permission *permission.Repository
	PostEvent  *postevent.Repository
	Revision   *revision.Repository
	Activity   *activity.Repository
	Search     *search.Repository
}

func New(
	db *database.Database,
	cfg *config.Config,
) (repos *Repositories, err error) {
	repos = new(Repositories)
	repos.db = db

	board := memo.New(memo.DEFAULT_TTL)

	var settingRepo *setting.Repository
	if settingRepo, err = setting.New(repos.db, cfg, board); err != nil {
		return nil, err
	}
	repos.Setting = settingRepo

	var groupRepo *group.Repository
	if groupRepo, err = group.New(repos.db, board); err != nil {
		return nil, err
	}
	repos.Group = groupRepo

	var userRepo *user.Repository
	if userRepo, err = user.New(repos.db); err != nil {
		return nil, err
	}
	repos.User = userRepo

	var categoryRepo *category.Repository
	if categoryRepo, err = category.New(repos.db, board); err != nil {
		return nil, err
	}
	repos.Category = categoryRepo

	var forumRepo *forum.Repository
	if forumRepo, err = forum.New(repos.db); err != nil {
		return nil, err
	}
	repos.Forum = forumRepo

	var topicRepo *topic.Repository
	if topicRepo, err = topic.New(repos.db); err != nil {
		return nil, err
	}
	repos.Topic = topicRepo

	var replyRepo *reply.Repository
	if replyRepo, err = reply.New(repos.db); err != nil {
		return nil, err
	}
	repos.Reply = replyRepo

	var attachmentRepo *attachment.Repository
	if attachmentRepo, err = attachment.New(repos.db); err != nil {
		return nil, err
	}
	repos.Attachment = attachmentRepo

	var apikeyRepo *apikey.Repository
	if apikeyRepo, err = apikey.New(repos.db); err != nil {
		return nil, err
	}
	repos.APIKey = apikeyRepo

	var permissionRepo *permission.Repository
	if permissionRepo, err = permission.New(repos.db, board); err != nil {
		return nil, err
	}
	repos.Permission = permissionRepo

	var posteventRepo *postevent.Repository
	if posteventRepo, err = postevent.New(repos.db); err != nil {
		return nil, err
	}
	repos.PostEvent = posteventRepo

	var revisionRepo *revision.Repository
	if revisionRepo, err = revision.New(repos.db); err != nil {
		return nil, err
	}
	repos.Revision = revisionRepo

	var activityRepo *activity.Repository
	if activityRepo, err = activity.New(repos.db); err != nil {
		return nil, err
	}
	repos.Activity = activityRepo

	var searchRepo *search.Repository
	if searchRepo, err = search.New(repos.db); err != nil {
		return nil, err
	}
	repos.Search = searchRepo

	return repos, nil
}

func (repos *Repositories) Startup() (err error) {
	if err = repos.Setting.Startup(); err != nil {
		return err
	}

	if err = repos.Group.Startup(); err != nil {
		return err
	}

	if err = repos.User.Startup(); err != nil {
		return err
	}

	if err = repos.Category.Startup(); err != nil {
		return err
	}

	if err = repos.Forum.Startup(); err != nil {
		return err
	}

	if err = repos.Topic.Startup(); err != nil {
		return err
	}

	if err = repos.Reply.Startup(); err != nil {
		return err
	}

	if err = repos.Attachment.Startup(); err != nil {
		return err
	}

	if err = repos.APIKey.Startup(); err != nil {
		return err
	}

	if err = repos.Permission.Startup(); err != nil {
		return err
	}

	if err = repos.Revision.Startup(); err != nil {
		return err
	}
	if err = repos.PostEvent.Startup(); err != nil {
		return err
	}

	if err = repos.Activity.Startup(); err != nil {
		return err
	}

	if err = repos.Search.Startup(); err != nil {
		return err
	}

	return nil
}

func (repos *Repositories) Shutdown() (err error) {
	if err = repos.Search.Shutdown(); err != nil {
		return err
	}

	if err = repos.Activity.Shutdown(); err != nil {
		return err
	}

	if err = repos.Revision.Shutdown(); err != nil {
		return err
	}
	if err = repos.PostEvent.Shutdown(); err != nil {
		return err
	}

	if err = repos.Permission.Shutdown(); err != nil {
		return err
	}

	if err = repos.APIKey.Shutdown(); err != nil {
		return err
	}

	if err = repos.Attachment.Shutdown(); err != nil {
		return err
	}

	if err = repos.Reply.Shutdown(); err != nil {
		return err
	}

	if err = repos.Topic.Shutdown(); err != nil {
		return err
	}

	if err = repos.Forum.Shutdown(); err != nil {
		return err
	}

	if err = repos.Category.Shutdown(); err != nil {
		return err
	}

	if err = repos.User.Shutdown(); err != nil {
		return err
	}

	if err = repos.Group.Shutdown(); err != nil {
		return err
	}

	if err = repos.Setting.Shutdown(); err != nil {
		return err
	}

	return nil
}
