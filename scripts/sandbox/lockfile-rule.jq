# Stage 1 lockfile rule (ADR-0021): prints one line per problem, nothing if the lockfile is OK.
# lockfile v2+ only; every installed package comes from the npm registry (or is bundled inside
# one); links point inside the repository. Used by stage1-npm.sh; tested in ci.yml (sandbox-canaries).
if (.lockfileVersion // 0) < 2 or (.packages | type) != "object" then "lockfileVersion < 2 or no .packages"
else .packages | to_entries[] | select(.key != "") | .key as $k | .value as $v
  | if $v.link == true then
      select(($v.resolved // "") | (startswith("/") or (split("/") | index("..")) != null)) | "\($k): link outside the repo"
    elif ($k | test("(^|/)node_modules/")) and ($v.inBundle != true) then
      select(($v.resolved // "") | startswith("https://registry.npmjs.org/") | not) | "\($k): resolved=\($v.resolved)"
    else empty end
end
