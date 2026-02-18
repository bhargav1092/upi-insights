# ✅ Pre-Deployment Checklist

Before deploying to Railway, ensure you have everything ready:

## 📋 Requirements

- [ ] **Node.js installed** (for Railway CLI)
  - Check: `node --version`
  - Install: https://nodejs.org

- [ ] **Git installed**
  - Check: `git --version`
  - Install: https://git-scm.com

- [ ] **Railway account created**
  - Sign up: https://railway.app
  - It's free!

- [ ] **Railway CLI installed**
  - Install: `npm install -g @railway/cli`
  - Check: `railway --version`

## 🔐 Security Setup

- [ ] **Choose a strong password**
  - At least 12 characters
  - Mix of letters, numbers, symbols
  - Example: `MyTeam@2025!Secure`

- [ ] **Choose username**
  - Keep it simple
  - Example: `yourcompany` or `finance-team`

## 📁 Files Ready

Your project already has:
- [x] `go.mod` - Dependencies
- [x] `*.go` files - Application code
- [x] `railway.json` - Railway config
- [x] `nixpacks.toml` - Build config
- [x] `.gitignore` - Ignore rules
- [x] `deploy-railway.sh` - Deployment script

## 🚀 Ready to Deploy?

### Quickest Way (Recommended):

```bash
cd upi-insights
./deploy-railway.sh
```

Follow the prompts!

### Manual Way:

1. Install Railway CLI:
   ```bash
   npm install -g @railway/cli
   ```

2. Login:
   ```bash
   railway login
   ```

3. Deploy:
   ```bash
   railway init
   railway up
   ```

4. Set credentials:
   ```bash
   railway variables set AUTH_USER=yourteam
   railway variables set AUTH_PASS=YourPassword123!
   ```

5. Open:
   ```bash
   railway open
   ```

## 🎯 After Deployment

- [ ] Test login at your Railway URL
- [ ] Upload a sample PDF
- [ ] Verify dashboard generates
- [ ] Share URL with team
- [ ] Document credentials securely
- [ ] Monitor usage in Railway dashboard

## 📞 Need Help?

**Railway Issues:**
- Docs: https://docs.railway.app
- Discord: railway.app/discord

**App Issues:**
- Check logs: `railway logs`
- Test locally: `go run . --server`

## 💰 Cost Reminder

- **Free tier:** 500 hours/month
- **Cost if exceeded:** ~$5-10/month
- **Perfect for:** Small teams, startups

---

**All set?** Run `./deploy-railway.sh` and you'll be live in 5 minutes! 🚀
