# 🚀 Deploy to Railway - Quick Guide

## Prerequisites

You need:
- ✅ Node.js installed (for Railway CLI)
- ✅ Git installed
- ✅ Railway account (free) - sign up at https://railway.app

---

## Step 1: Install Railway CLI

**On macOS:**
```bash
brew install railway
```

**On Linux/Windows:**
```bash
npm install -g @railway/cli
```

**Verify installation:**
```bash
railway --version
```

---

## Step 2: Login to Railway

```bash
railway login
```

This opens your browser - click "Authorize" and you're logged in!

---

## Step 3: Deploy (Easiest Way)

```bash
cd upi-insights
./deploy-railway.sh
```

The script will:
- ✅ Initialize git repository
- ✅ Create Railway project
- ✅ Deploy your app
- ✅ Set up authentication
- ✅ Give you the URL

**That's it!** 🎉

---

## Step 4: Get Your URL

```bash
railway open
```

Your app opens in the browser!

Your URL looks like:
`https://upi-insights-production.up.railway.app`

---

## Manual Deployment (Alternative)

If you prefer manual control:

```bash
# 1. Initialize
cd upi-insights
git init
git add .
git commit -m "Initial commit"

# 2. Create Railway project
railway init

# 3. Deploy
railway up

# 4. Set credentials
railway variables set AUTH_USER=yourteam
railway variables set AUTH_PASS=YourSecurePassword123

# 5. Get URL
railway open
```

---

## Configure Authentication

**Set your login credentials:**

```bash
railway variables set AUTH_USER=yourteam
railway variables set AUTH_PASS=SecurePassword123!
```

⚠️ **Use a strong password!** This protects your app.

---

## View Logs

```bash
railway logs
```

Shows real-time logs of your application.

---

## Check Status

```bash
railway status
```

Shows deployment status and resource usage.

---

## Update Your App

Made changes? Deploy updates:

```bash
git add .
git commit -m "Updated features"
railway up
```

Live in ~30 seconds!

---

## Share with Your Team

```
Hi team! 💰

Analyze your UPI transactions:
🔗 https://your-app.up.railway.app

Login: yourteam / [password]

Just upload your bank statement PDF!
```

---

## Cost

**Free Tier:**
- 500 hours/month execution
- $5 credit/month
- Perfect for small teams

**If you exceed:**
- ~$5-10/month for moderate use

---

## Troubleshooting

**"Railway command not found"**
- Reinstall: `npm install -g @railway/cli`

**"Not logged in"**
- Run: `railway login`

**"Deployment failed"**
- Check logs: `railway logs`
- Verify code: Test locally first

**"Can't access URL"**
- Wait 2 minutes after deployment
- Check status: `railway status`

---

## Useful Commands

```bash
railway login          # Login to Railway
railway init           # Initialize project
railway up             # Deploy
railway open           # Open app in browser
railway logs           # View logs
railway status         # Check status
railway variables      # List env variables
railway variables set  # Set env variable
railway down           # Delete deployment
```

---

## Next Steps

1. ✅ Deploy your app
2. ✅ Set strong password
3. ✅ Test the upload
4. ✅ Share with team
5. ✅ Monitor usage

---

## Support

**Railway:**
- Docs: https://docs.railway.app
- Discord: https://railway.app/discord

**Your App:**
- Test locally: `go run . --server`
- Check logs: `railway logs`

---

**You're ready to deploy!** 🚀

Run: `./deploy-railway.sh`
