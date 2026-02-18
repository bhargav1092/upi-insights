#!/usr/bin/env python3
"""
Extract transactions from POP UPI statement PDF.
Outputs JSON to stdout for consumption by Go app.
Usage: python3 extract_transactions.py <pdf_path>
"""

import sys
import json
import re
import warnings
warnings.filterwarnings('ignore')

def extract_text(pdf_path):
    try:
        import pdfplumber
        lines = []
        with pdfplumber.open(pdf_path) as pdf:
            for page in pdf.pages:
                text = page.extract_text()
                if text:
                    lines.extend(text.split('\n'))
        return lines
    except Exception as e:
        print(json.dumps({"error": f"pdfplumber failed: {e}"}), file=sys.stderr)
        return []

def extract_name_from_vpa(vpa):
    """
    Extract human-readable name from UPI VPA.
    e.g. blinkit.payu@hdfcbank -> Blinkit
         9876543210@ybl -> 9876543210
         krishna@okicici -> KRISHNA
         popupi-transactionstatement@icici -> POPUPI
    """
    if not vpa or '@' not in vpa:
        return vpa
    local = vpa.split('@')[0]
    # Remove common prefixes/suffixes
    local = re.sub(r'\.?(payu|upi|pay|app|wallet)$', '', local, flags=re.I)
    # Split on dots, dashes - take the meaningful parts
    parts = re.split(r'[.\-_]', local)
    # Filter out pure numbers (phone numbers) unless that's all there is
    named = [p for p in parts if not re.match(r'^\d+$', p)]
    if named:
        name = ' '.join(named[:2])  # First two meaningful parts
    else:
        name = parts[0]  # Just use the number
    return name.strip().title()

def parse_transactions(lines):
    transactions = []
    
    # POP UPI statement format:
    # DD/MM/YYYY HH:MM  <payer_vpa>  <payee_vpa>  <payee_name>  ₹amount  send/receive  success/failed  <ref>
    # Lines are sometimes split across multiple rows
    
    # Join all lines into one big string for regex matching
    full_text = ' '.join(lines)
    
    # Pattern: date, optional time, then content until ₹amount, then send/receive, success/failed
    date_pattern = re.compile(
        r'(\d{2}/\d{2}/\d{4})'           # DD/MM/YYYY
        r'(?:\s+\d{2}:\d{2})?'            # optional HH:MM
        r'\s+(.*?)'                        # content between date and amount
        r'₹([\d,]+(?:\.\d+)?)'           # ₹amount
        r'\s*(send|receive)'              # direction
        r'\s*(success|failed)',           # status
        re.DOTALL
    )
    
    for m in date_pattern.finditer(full_text):
        date_str = m.group(1)
        middle = m.group(2).strip()
        amount_str = m.group(3).replace(',', '')
        direction = m.group(4).lower()
        status = m.group(5).lower()
        
        if status == 'failed':
            continue
            
        try:
            amount = float(amount_str)
        except:
            continue
            
        if amount <= 0:
            continue
        
        # Parse date
        try:
            from datetime import datetime
            date = datetime.strptime(date_str, '%d/%m/%Y')
            date_iso = date.strftime('%Y-%m-%d')
        except:
            continue
        
        # Extract payee name from the middle section
        # Middle typically: payer_vpa payee_vpa PayeeName  OR just PayeeName
        description = extract_description(middle)
        
        actual_amount = -amount if direction == 'send' else amount
        
        transactions.append({
            "date": date_iso,
            "description": description,
            "amount": actual_amount,
            "type": direction,
            "category": categorize(description, actual_amount)
        })
    
    return transactions

def extract_description(text):
    """Extract the human-readable payee name from the middle chunk of a transaction line."""
    if not text:
        return "Unknown"
    
    # Remove VPAs - but save them for name extraction
    vpas = re.findall(r'\S+@\S+', text)
    
    # Remove the VPAs from text
    cleaned = re.sub(r'\S+@\S+', ' ', text)
    # Remove time patterns
    cleaned = re.sub(r'\d{2}:\d{2}', ' ', cleaned)
    # Remove reference numbers (long digit strings)
    cleaned = re.sub(r'\b\d{10,}\b', ' ', cleaned)
    # Clean up
    cleaned = re.sub(r'\s+', ' ', cleaned).strip()
    cleaned = cleaned.strip('- /|.')
    
    # If we got a clean name, use it
    if cleaned and len(cleaned) >= 2 and not cleaned.isdigit():
        # Avoid returning UPI method names
        skip = {'UPIIntent', 'UPI', 'Intent', 'QR', 'Collect'}
        words = [w for w in cleaned.split() if w not in skip]
        if words:
            return ' '.join(words[:4])  # Max 4 words
    
    # Fall back: extract name from the payee VPA (last VPA before amount is usually payee)
    if vpas:
        # Try the last VPA (payee)
        name = extract_name_from_vpa(vpas[-1])
        if name and len(name) >= 2:
            return name
        # Try second-to-last if last looks like bank VPA
        if len(vpas) >= 2:
            name = extract_name_from_vpa(vpas[-2])
            if name and len(name) >= 2:
                return name
    
    return "Unknown"

def categorize(desc, amount):
    """Categorize transaction based on description."""
    if amount > 0:
        # Positive amount = income
        d = desc.lower()
        # Small receives are likely refunds, not income
        if amount < 1000:
            return "Refunds"
        return "Income"
    
    d = desc.lower()
    
    food = ['blinkit', 'zomato', 'swiggy', 'food', 'restaurant', 'cafe', 'pizza',
            'burger', 'dominos', 'mcdonald', 'kfc', 'grofers', 'dunzo', 'bigbasket',
            'zepto', 'instamart', 'magicpin', 'eatsure', 'rebel', 'naturals']
    transport = ['uber', 'ola', 'rapido', 'metro', 'petrol', 'fuel', 'parking',
                 'namma', 'bmtc', 'irctc', 'railway', 'flight', 'bus', 'cab', 'auto']
    shopping = ['amazon', 'flipkart', 'myntra', 'ajio', 'meesho', 'nykaa', 'mall',
                'store', 'shop', 'market', 'ikea', 'decathlon', 'pepperfry']
    subscriptions = ['netflix', 'spotify', 'prime', 'youtube', 'hotstar', 'disney',
                     'apple', 'google', 'microsoft', 'cred', 'jio', 'airtel', 'vi',
                     'zee5', 'sonyliv', 'mxplayer', 'gaana', 'jiosaavn']
    bills = ['electricity', 'water', 'gas', 'bill', 'rent', 'recharge', 'mobile',
             'broadband', 'wifi', 'telecom', 'utility', 'bescom', 'bbmp', 'tneb',
             'mseb', 'adani', 'tata power', 'maintenance', 'society']
    health = ['pharmacy', 'pharmeasy', 'apollo', 'hospital', 'doctor', 'medical',
              'clinic', 'health', 'orange', '1mg', 'netmeds', 'medplus', 'lab',
              'diagnostic', 'gym', 'cult', 'yoga']
    entertainment = ['movie', 'cinema', 'pvr', 'inox', 'game', 'bookmyshow',
                     'ticketmaster', 'carnival', 'escape', 'fun']
    finance = ['loan', 'emi', 'insurance', 'mutual', 'fund', 'stock', 'trading',
               'zerodha', 'groww', 'paytm', 'phonepe', 'gpay', 'invest', 'sip',
               'hdfc', 'icici', 'sbi', 'axis', 'kotak', 'credit', 'neft', 'rtgs']
    education = ['course', 'education', 'tuition', 'school', 'college', 'udemy',
                 'coursera', 'byju', 'unacademy', 'vedantu', 'book']
    
    checks = [
        (food, 'Food & Dining'),
        (transport, 'Transportation'),
        (shopping, 'Shopping'),
        (subscriptions, 'Subscriptions'),
        (bills, 'Bills & Utilities'),
        (health, 'Healthcare'),
        (entertainment, 'Entertainment'),
        (finance, 'Financial Services'),
        (education, 'Education'),
    ]
    
    for keywords, category in checks:
        if any(kw in d for kw in keywords):
            return category
    
    return "Others"

def main():
    if len(sys.argv) < 2:
        print(json.dumps({"error": "Usage: extract_transactions.py <pdf_path>"}))
        sys.exit(1)
    
    pdf_path = sys.argv[1]
    lines = extract_text(pdf_path)
    
    if not lines:
        print(json.dumps({"error": "Could not extract text from PDF"}))
        sys.exit(1)
    
    transactions = parse_transactions(lines)
    
    if not transactions:
        # Debug: output first 50 lines to help diagnose
        debug = {"error": "No transactions found", "debug_lines": lines[:50]}
        print(json.dumps(debug))
        sys.exit(1)
    
    print(json.dumps({"transactions": transactions}))

if __name__ == '__main__':
    main()
