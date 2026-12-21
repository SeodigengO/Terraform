Books API | Go, AWS Lambda, DynamoDB & Terraform

A serverless REST API built using Go, AWS Lambda, Amazon API Gateway, DynamoDB, and Terraform.

This project allows users to create, retrieve, update, and delete books using HTTP requests.

The application automatically generates unique IDs (UUIDs) and creation timestamps for each book.

The infrastructure is managed using Terraform, allowing anyone to deploy the application using their own AWS account.

🚀 Features
Create books with automatically generated UUIDs.
Retrieve books ordered from oldest to newest.
Update existing books.
Delete existing books.
Prevent duplicate book IDs.
Return appropriate HTTP status codes.
Deploy AWS infrastructure using Terraform.
🏗️ Architecture

The application uses the following technologies:

Technology	Purpose
Go	Backend application logic
AWS Lambda	Runs the Go application
Amazon API Gateway	Exposes the API endpoints
Amazon DynamoDB	Stores book information
AWS IAM	Manages permissions
Terraform	Creates and manages AWS infrastructure
Postman	Tests the API endpoints

Application flow:

Client → API Gateway → AWS Lambda → DynamoDB

🛠️ Prerequisites

Before running this project, make sure you have:

AWS Account: https://aws.amazon.com/
AWS CLI: https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html
Go: https://go.dev/dl/
Terraform: https://developer.hashicorp.com/terraform/install
Git: https://git-scm.com/downloads
Postman: https://www.postman.com/downloads/
WSL (Windows users): https://learn.microsoft.com/en-us/windows/wsl/install

Note: I used Windows Subsystem for Linux (WSL) as my terminal throughout this project. The commands below are written for a Linux/WSL environment.

You will also need AWS permissions to create and manage Lambda, DynamoDB, IAM and API Gateway resources.

🔑 Step 1: Configure AWS

Before deploying the project, connect your local environment to your AWS account.

1. Generate AWS credentials
Sign in to the AWS Management Console.
Search for IAM.
Select Users.
Select your IAM user.
Open the Security credentials tab.
Under Access keys, select Create access key.
Choose the Command Line Interface (CLI) use case.
Follow the instructions to create your access key.

You will receive:

Access Key ID: Identifies your AWS access key.
Secret Access Key: Used to authenticate requests to AWS.

Keep these credentials private.

Important: Do not use your AWS root account's access keys. Use an appropriately permissioned IAM identity. Temporary credentials through IAM Identity Center are preferable where available.

2. Configure AWS CLI

Open your WSL terminal and run:

aws configure

Enter the following:

AWS Access Key ID: YOUR_ACCESS_KEY_ID
AWS Secret Access Key: YOUR_SECRET_ACCESS_KEY
Default region name: us-east-1
Default output format: json

The region is us-east-1 because that is the AWS region configured in this project's Terraform provider.

3. Verify your AWS connection

Run:

AWS Access Key ID: YOUR_ACCESS_KEY_ID
AWS Secret Access Key: YOUR_SECRET_ACCESS_KEY
Default region name: us-east-1
Default output format: json

If successful, AWS will return information about your account and IAM identity.

Your local environment is now connected to AWS.

💻 Step 2: Clone the Repository

Open your WSL terminal.

Run:

git clone https://github.com/YOUR-USERNAME/Books-API.git

Replace YOUR-USERNAME with the actual GitHub username.

Navigate into the project:

cd Books-API
📦 Step 3: Build the Go Application
1. Navigate to the Code directory

From the project root:

cd Code
2. Download dependencies

Run:

go mod download

This downloads the packages required by the Go application.

3. Build the Lambda executable

Run:

GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap .

Why?

AWS Lambda uses a Linux environment.

This command builds the Go application into an executable named bootstrap, required by the provided.al2023 Lambda runtime.

The command assumes the Lambda architecture is x86_64.

4. Create the ZIP file

Run:

zip -j book-service.zip bootstrap

Why?

AWS Lambda requires the executable to be packaged into a ZIP file for this deployment.

Terraform will upload book-service.zip when deploying the Lambda function.

Your application is now packaged and ready for deployment.

☁️ Step 4: Deploy Using Terraform

Terraform automatically creates the AWS resources required by the Books API.

1. Navigate to the Terraform directory

From the Code directory:

cd ../Terraform/environments/dev
2. Initialize Terraform
terraform init

Why?

Downloads the required Terraform providers and initializes the working directory.

3. Validate the configuration
terraform validate

Why?

Checks the Terraform configuration for errors before deployment.

4. Preview the deployment
terraform plan

Why?

Shows which AWS resources Terraform intends to create, update or delete.

Review the plan before continuing.

5. Deploy the infrastructure
terraform apply

Why?

Creates the AWS resources needed to run the Books API.

Terraform will ask for confirmation.

Type:

yes

Once Terraform completes successfully, your application should be deployed to AWS.

Note: AWS resources may incur charges. Review your AWS usage and billing.

🧪 Step 5: Test the API Using Postman

Once Terraform finishes deploying, test the API using Postman.

1. Get your API Gateway URL
Sign in to the AWS Management Console.
Search for API Gateway.
Open the deployed books-api.
Navigate to Stages.
Select the dev stage.
Copy the Invoke URL.

Your URL will look similar to:

https://YOUR-API-ID.execute-api.us-east-1.amazonaws.com/dev
2. Open Postman
Open Postman.
Create a new HTTP request.
Select the HTTP method.
Enter your API endpoint.
For POST and PUT requests, select Body → raw → JSON.
Click Send.
Create a Book

Method: POST

Endpoint:

YOUR-API-URL/books

Request body:

{
    "title": "Atomic Habits",
    "author": "James Clear"
}

Expected response: 201 Created

The API automatically generates a UUID and creation timestamp.

Copy the generated UUID for the next tests.

Retrieve Books

Method: GET

Endpoint:

YOUR-API-URL/books

Expected response: 200 OK

Returns all books stored in DynamoDB, ordered from oldest to newest.

Update a Book

Method: PUT

Endpoint:

YOUR-API-URL/books

Request body:

{
    "id": "YOUR-GENERATED-UUID",
    "title": "Atomic Habits Updated",
    "author": "James Clear"
}

Expected response: 200 OK

Replace YOUR-GENERATED-UUID with the UUID returned when creating the book.

If the book does not exist, the API returns 404 Not Found.

Delete a Book

Method: DELETE

Endpoint:

YOUR-API-URL/books/YOUR-GENERATED-UUID

Expected response: 200 OK

The book is deleted from DynamoDB.

If the book does not exist, the API returns 404 Not Found.

📋 HTTP Status Codes
Status Code	Meaning
200	Request successful
201	Book created successfully
400	Invalid request
404	Book not found
409	Duplicate book ID
500	Internal server error