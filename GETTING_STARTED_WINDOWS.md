# Getting Started on Windows

This guide gets the starter project onto your computer and prepares it for GitHub. It assumes Windows and PowerShell.

## 1. Extract and open the project

1. Download `opsvision-starter.zip` from the conversation.
2. In File Explorer, right-click the ZIP and choose **Extract All...**.
3. Extract it to a simple development folder, for example `C:\Users\<your-user>\Projects`.
4. Open Visual Studio Code, choose **File → Open Folder...**, and select the extracted `opsvision` folder (the folder containing `README.md`).

## 2. Check the tools

Open **Terminal → New Terminal** in VS Code and run:

```powershell
go version
git --version
```

The initial backend module uses Go 1.23. If either command is not recognized, install Go or Git for Windows, then restart VS Code.

## 3. Run the existing tests

From the repository root, run:

```powershell
cd backend
go test ./... -cover
go vet ./...
go test -race ./...
```

Then return to the repository root with `cd ..`.

## 4. Create the local Git repository

Run these commands from the `opsvision` root folder (the one containing `README.md`):

```powershell
git init -b main
git add .
git status
```

Review the file list. Do not add passwords, API keys, or other secrets. Then create the first commit:

```powershell
git commit -m "chore: initialize OpsVision project"
```

If Git asks for your identity, configure your author name and email using `git config --global user.name` and `git config --global user.email`. Use the email associated with GitHub if you want the commit attributed to your account.

## 5. Create the GitHub repository

On GitHub, create a new repository named `opsvision`. Choose **Public** if you want recruiters to see it. Do not initialize it with a README, license, or `.gitignore`, because those files are already in this project.

GitHub will show a repository URL. In the VS Code terminal, connect and push your local repository (replace the placeholder with your actual GitHub username):

```powershell
git remote add origin https://github.com/<your-username>/opsvision.git
git push -u origin main
```

Complete GitHub's sign-in prompt if one appears.

## 6. Verify

Refresh the GitHub repository page. You should see `README.md`, `PRODUCT_REQUIREMENTS.md`, `backend/`, `docs/`, and the other project files. The first commit date will reflect when you publish the repository.

## Important

The ZIP is a starter project, not a pre-connected GitHub repository. It intentionally contains no `.git` history and no remote. You will create those on your computer as part of learning the workflow.
