# Rebase Lab

Use this lab on Day 14.

## Create a messy history

```bash
git checkout -b rebase-lab
echo "one" > lab.txt
git add lab.txt && git commit -m "wip"
echo "two" >> lab.txt
git add lab.txt && git commit -m "fix stuff"
echo "three" >> lab.txt
git add lab.txt && git commit -m "final maybe"
```

## Clean it

```bash
git rebase -i HEAD~3
```

Rewrite the commits into meaningful messages:

- `docs: add rebase lab file`
- `docs: expand rebase lab example`

## Recovery demo

```bash
git reflog
git reset --hard HEAD@{1}
```
