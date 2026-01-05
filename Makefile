develop:
	air 
	pnpm dev

swagger:
	echo "Generating swagger documentation..."
	swag init -g apps/api/**/**/*.go -o apps/api/docs
