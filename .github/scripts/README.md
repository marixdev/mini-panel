# Release announcements

After the signed GitHub release is published, the Release workflow sends the
English changelog to Telegram and creates a topic in **News & Releases**
(category ID 1) on https://forum.mpanel.biz.

Create a NodeBB user token for an account with permission to view, read and
create topics in that category. In the repository's GitHub Actions secrets, add
it as `NODEBB_RELEASE_TOKEN`. Use a user token so each topic is attributed to
its owner.

The forum step checks for a topic with the same release title before posting.
Telegram, the forum, and the already published GitHub release can succeed
independently. Check the forum step log for its topic link or configuration
error. To preview the payload without posting, set `DRY_RUN=1` and invoke
`nodebb-release.py VERSION NOTES_FILE RELEASE_URL`.
