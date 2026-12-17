
# URL Shorthener TodoChecklist

- [ ] Database Integration : Redis or PostgreSQL to get persist URLS
- [ ] Custom Shortkey Generation: Allow User to generate own shortkeys
- [ ] Short URL Click Counter: Add click counter and record this data in your DB
- [ ] TTL (Time To Live) Expiration of URL : add 24 hours expiration for shorthened URLs
- [ ] User Authentication : Let users create accounts to manage their short URLs
- [ ] API Rate Limiting : Use middleware to limit requests per IP (e.g., 100 requests/hour).
- [ ] QR Code Generation: Generate a QR code for the short URL (e.g., using github.com/skip2/go-qrcode).
- [ ] Link Preview : Fetch the title/description of the original URL (e.g., using OpenGraph metadata)
- [ ] Bulk Shortening: Accept a list of URLs and return multiple short keys in one request.
- [ ] Deployment: Dockerize the app and deploy to Fly.io, Railway, or AWS.
