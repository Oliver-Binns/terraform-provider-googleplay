# Terraform Provider for Google Play Console

This repository is a [Terraform](https://www.terraform.io) provider for managing resources in the [Google Play Console](https://developers.google.com/android-publisher/api-ref/rest).

This project is [available on the Terraform Registry](https://registry.terraform.io/providers/Oliver-Binns/googleplay/latest).

## Usage

### Provider

Start by declaring a Google Play provider.

This should contain:

- Your Google Play developer ID, this is a 19-digit number that can be found in the Google Play Console.
- Authentication credentials for the Google Play Developer API. You can provide these either as a base64 encoded string representation of your Google Service Account JSON file, or by setting the `GOOGLE_APPLICATION_CREDENTIALS` environment variable. Refer to the [Google Developer documentation](https://developers.google.com/android-publisher/getting_started/?hl=en) for more details.

```hcl
provider "googleplay" {
  service_account_json_base64 = filebase64(pathexpand("~/service-account.json"))
  developer_id                = "5166846112789481453"
}
```

Alternatively, authenticate using Application Default Credentials by setting the `GOOGLE_APPLICATION_CREDENTIALS` environment variable to the path of your service account JSON file:

```shell
export GOOGLE_APPLICATION_CREDENTIALS=$HOME/service-account.json
```

```hcl
provider "googleplay" {
  developer_id = "5166846112789481453"
}
```

### Managing users

You can manage Google Play Console users as a Terraform resource (`googleplay_user`).

Each user requires an email address that they will use to authenticate with the Google Play Console.

A set of [Developer Account permissions](https://developers.google.com/android-publisher/api-ref/rest/v3/users#DeveloperLevelPermission) is required and must include at least one permission.

```hcl
resource "googleplay_user" "oliver" {
  email              = "example@oliverbinns.co.uk"
  global_permissions = ["CAN_SEE_ALL_APPS", "CAN_MANAGE_DRAFT_APPS_GLOBAL"]
}
```

### App specific permissions

Users can be granted specific permissions to a particular app using the `googleplay_app_iam` resource.

Each App IAM resource declares:
- the email of the user who should be granted access 
- the 19-digit app ID 
- the set of permissions to be granted

```hcl
resource "googleplay_app_iam" "test_app" {
  app_id  = "0000000000000000000"
  user_id = googleplay_user.oliver.email
  permissions = [
    "CAN_REPLY_TO_REVIEWS"
  ]
}
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the project
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Pull request titles must follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), as they decide the next release version.

To check your commit messages locally, enable the Git hooks:

```shell
git config core.hooksPath hooks
```

### Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install), using the version in [`go.mod`](go.mod) or later

### Developing the provider

```shell
make install    # build the provider and install it in $GOPATH/bin
make test       # run unit tests
make lint       # run golangci-lint
make generate   # update docs
```

### Acceptance tests

Acceptance tests create and change resources in a real Google Play account. To run them, set `GOOGLE_APPLICATION_CREDENTIALS`, then run:

```shell
make testacc
```
