# Contributing

## Security

If you think you have found a **security issue**, please do not mention it in this repository.
Instead, send an email to `security@thegeeklab.de` with as many details as possible so it can be handled confidential.

## Bug Reports and Feature Requests

If you have found a **bug** or have a **feature request** please use the search first in case a similar issue already exists.
If not, please create an issue in this repository.

## Code

If you would like to fix a bug or implement a feature, please fork the repository and create a Pull Request.

Before you start any Pull Request, it is recommended that you create an issue to discuss first if you have any
doubts about requirement or implementation. That way you can be sure that the maintainer(s) agree on what to change and how,
and you can hopefully get a quick merge afterwards.

Pull Requests can only be merged once all status checks are green.

## Development

See also [Hashicorp's Terraform Provider tutorial](https://developer.hashicorp.com/terraform/tutorials/providers-plugin-framework/providers-plugin-framework-provider).

### Running a local Gitea instance

```bash
docker run -p 3000:3000 gitea/gitea:latest-rootless
```

Visit <http://localhost:3000> and go through the setup:

1. URL: <http://localhost:3000>
2. Username: `gitea_admin`
3. Password: `gitea_admin`
4. Email: `admin@gitea.local`

### Using the local version of the Provider

- Run `go install .` to install the provider binary.
- Use a `.terraformrc` file to point to that binary instead of the Terraform registry.

See Terraform docs on [development overrides for provider developers](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers).

Example `~/.terraformrc` file:

```hcl
provider_installation {

  dev_overrides {
      "thegeeklab/gitea" = "/home/<username>/go/bin"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}
```

### Applying the example module

With the local provider and the local Gitea instance set up as described above, navigate into `examples/` and run Terraform commands.

## Do not force push to your Pull Request branch

Please do not force push to your Pull Request branch after you have created your Pull Request, as doing so makes it harder for us to review your work.
Pull Requests will always be squashed by us when we merge your work. Commit as many times as you need in your Pull Request branch.

## Re-requesting a review

Please do not ping your reviewer(s) by mentioning them in a new comment. Instead, use the re-request review functionality.
Read more about this in the [GitHub docs, Re-requesting a review](https://docs.github.com/en/free-pro-team@latest/github/collaborating-with-community/working-with-pull-requests/incorporating-feedback-in-your-pull-request#re-requesting-a-review).
