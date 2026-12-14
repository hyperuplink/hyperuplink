# Deleting your account

![The deletion page](deletion.webp)

Deleting your account takes your current password, plus a current code where you
have two-factor authentication switched on, and ends every session and API key
of the account at once. Your account is then renamed to `deleted-` and the first
twelve hex digits of its id, and it loses its address, signature, picture,
two-factor setup and recovery codes. Nobody can register your old username
again, in any mix of upper and lower case.

You choose what happens to your posts. _Keep my topics and replies_ leaves them
where they are under the new name. _Delete my topics and replies_ removes every
topic and reply you wrote, together with the replies of other members in your
topics, the way a moderator's deletion does. Either way the deletion can't be
undone from the board, and an administrator who has to erase more than that does
so in the database.

As the last administrator who is neither banned nor deleted, you can't delete
your account until another administrator exists.

The page itself: [Account → Security → Delete account]({{ hrefTo
"account/deletion" }})
