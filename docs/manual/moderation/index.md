# Moderation

Moderators keep a category in order. An administrator makes someone a moderator
by giving one of their groups the level _Read, Write, Moderate_ in a category on
the [permissions]({{ manual "admin/permissions" }}) page, and administrators
moderate every category. A moderator gets a _Moderation_ menu, and a _Moderate_
button on every post in the categories they moderate.

## Moderating a post

![The moderation page of a post](moderate.webp)

_Moderate_ opens a page with the post, its state and the number of its open
reports, followed by the actions and the earlier versions of the post. Every
action takes an optional reason, which goes into the moderation log.

- _Edit_: edits the post the way its author would, a locked topic included.
- _Delete_: deletes the post, and a topic together with its replies.
- _Mark as spam_: hides the post like a deletion and keeps it for review.
- _Restore_: brings back a post that was deleted or marked as spam. A topic
  comes back with the replies its deletion took, while a reply that was deleted
  on its own before stays deleted.
- _Approve_: publishes a post that waits for approval as the first post of an
  account, where the [new account settings]({{ manual "admin/auth" }}) hold
  first posts.
- _Dismiss reports_: closes the open reports of the post without changing it.
- _Lock_ and _Unlock_: a locked topic takes no new replies, and its authors
  can't edit their posts in it, while moderators still can.
- _Pin_ and _Unpin_: a pinned topic is listed first in its forum.
- _Move_: moves the topic into another forum you moderate. If the target forum
  has a topic with the same address, the moved one gets a number appended.

Administrators also get _Ban author_ on the moderation page and in each row of
the queue, which opens the [ban form]({{ manual "admin/users" }}) for the author
of that post and closes the post's open reports once the ban is saved. Deleting
a post, marking it as spam and restoring it close its open reports as well. A
post that is deleted or marked as spam is gone for everyone else, from the
search and the counts too, and stays reachable on its moderation page.

## Queue

![The moderation queue](queue.webp)

_Moderation → Moderation queue_ lists the open reports of the categories you
moderate, with the post, its author, the reason, who reported it and when, and
the post links to its moderation page. _Resolved_ lists the closed reports with
their outcome. Above the reports, _Waiting for approval_ lists the held topics
and replies of your categories, oldest first, each with a link to its moderation
page, where _Approve_ publishes it and _Delete_ rejects it.

## Log

_Moderation → Moderation log_ lists what moderators did in your categories, with
the moderator, the action, the post, the reason and the time. A moderator's
actions on their own posts aren't logged, and administrators find the same
entries in [Logs]({{ manual "admin/logs" }}).

The page itself: [Moderation]({{ hrefTo "moderation" }})
