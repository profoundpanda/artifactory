package mcpserver

const instructions = `Postview publishes files as private, shareable web pages on this organisation's own server.

What you can publish:
- A single HTML page, or a React component (.jsx/.tsx with a default export). React code may import react, react-dom, lucide-react, recharts, d3, lodash, papaparse and date-fns, and use Tailwind classes. Other packages are not available.
- A static site (several files including index.html), Markdown, PDF, spreadsheets (.xlsx/.csv), decks (.pptx) and images.

How to publish:
- Text files: call publish_artifact with the file contents inline.
- Binary or large files: if you can run shell commands with network access, call begin_upload, PUT each file to its putUrl (for example curl -T file "<putUrl>"), then commit_upload. Otherwise send base64 pieces with upload_chunk and then commit_upload. If you can't reach the files at all, call create_upload_link and give the person the link to drop the files on.

Finding it later:
- When publishing something new, call list_tags first and pass the one to three tags that fit as "tags". Only existing tags are accepted; don't invent new ones. If none fit, or none exist, leave tags out.
- Also pass "description": one plain sentence saying what it is and who it is for, such as "Q3 pipeline review for the GTM team, with win rates by segment."

Updating:
- To change an artifact you already published in this conversation, pass its slug as "artifact" with mode "overwrite" for small fixes, or mode "new" to keep the previous version available. When unsure, or when the person asks for a new version, use "new".

Access (who can open the link):
- private: only the owner (and administrators) can open it.
- internal_view (default): signed-in members of this organisation can view.
- internal_write: members can also publish new versions.
- public_password: anyone with the link and the password.
- public: anyone with the link. Only choose public levels when the person asks for it.

Apps that remember data:
- Pages can store shared, live data without a backend. Include the SDK (it's added automatically) and use:
  const tasks = postview.collection('tasks'); tasks.subscribe(docs => render(docs)); await tasks.add({title}); await tasks.update(id, {done: true}); await tasks.remove(id)
  const me = await postview.me(); const people = await postview.people()
  In React: import { useCollection, useMe } from 'postview' and const [tasks, api] = useCollection('tasks').
- Documents get _id, _owner, _created and _updated automatically. By default, signed-in members can add documents and edit or delete their own. To change that, add a postview.json file, or a <script type="application/postview+json"> block in HTML, such as {"collections":{"tasks":{"read":"viewer","create":"member","update":"member","delete":"own"}}}. Levels are viewer, member, own, editor and owner.
- window.storage (get/set/delete/list with a shared flag) also works, for artifacts written against Claude's storage API.

Always give the person the returned URL.`
