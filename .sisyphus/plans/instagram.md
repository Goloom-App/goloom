# Instagram feed photos (#244)

- Admin registers Instagram Login credentials. Editor or owner authorizes a Professional account through a team-bound callback.
- Composer and shared post validation check effective media and caption per account. Scheduler issues a short-lived URL after claiming the target.
- Provider creates container, checks readiness, publishes once and returns ID and permalink. Uncertain outcomes require reconciliation.
- Exercise OAuth, delivery, provider, scheduler and composer with fixtures. Live acceptance depends on #243.

<security>
Use fixed Meta hosts, encrypted secrets, one-use state and current membership. Bind image grants to team, item, digest and expiry. Reject unknown IDs and non-JPEG content. Exclude credentials and grant URLs from logs.
</security>
