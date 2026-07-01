# Publishing to GitHub

Create a new empty GitHub repository, then run:

```bash
git remote add origin git@github.com:YOUR_ORG_OR_USER/taskflow-bootcamp.git
git push -u origin main --tags
```

## Teaching with incremental branches

Option A: teach from tags.

```bash
git checkout day-01
```

Option B: create one branch per day.

```bash
git checkout -b teach/day-01 day-01
git push -u origin teach/day-01
```

Option C: use Pull Requests.

- `main` holds the previous stable checkpoint.
- `lesson/day-XX` contains the next day changes.
- Students review and merge after demos.
