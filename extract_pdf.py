#!/usr/bin/env python3
"""
PDF text extractor for POP UPI statements.
Uses font encoding maps to decode custom-encoded text.
"""
import sys
import re
import zlib

def parse_cmap(cmap_text):
    """Parse a CMap/ToUnicode stream into a byte->char dictionary."""
    mapping = {}
    
    # Parse beginbfchar entries: <hex> <unicode>
    for match in re.finditer(r'<([0-9A-Fa-f]{2})>\s+<([0-9A-Fa-f]{4})>', cmap_text):
        src = int(match.group(1), 16)
        dst = chr(int(match.group(2), 16))
        mapping[src] = dst
    
    # Parse beginbfrange entries: <start> <end> <unicode>
    for match in re.finditer(r'<([0-9A-Fa-f]{2})>\s+<([0-9A-Fa-f]{2})>\s+<([0-9A-Fa-f]{4})>', cmap_text):
        start = int(match.group(1), 16)
        end = int(match.group(2), 16)
        base = int(match.group(3), 16)
        for i in range(end - start + 1):
            mapping[start + i] = chr(base + i)
    
    return mapping

def extract_text_from_pdf(pdf_path):
    with open(pdf_path, 'rb') as f:
        data = f.read()
    
    # Find all streams and their positions
    stream_pattern = re.compile(b'stream\r?\n(.*?)\r?\nendstream', re.DOTALL)
    streams = []
    for m in stream_pattern.finditer(data):
        try:
            decompressed = zlib.decompress(m.group(1))
            streams.append(decompressed.decode('utf-8', errors='ignore'))
        except:
            streams.append('')
    
    # Extract all font mappings (cmaps)
    cmaps = []
    for s in streams:
        if 'beginbfchar' in s or 'beginbfrange' in s:
            cmaps.append(parse_cmap(s))
    
    # Extract text from content streams using all cmaps
    all_text = []
    
    for s in streams:
        if 'BT' not in s:  # Skip non-text streams
            continue
        
        # Find all text-rendering blocks
        page_text = []
        
        # Try each cmap to decode hex strings
        hex_strings = re.findall(r'<([0-9A-Fa-f]+)>\s*Tj', s)
        
        for hex_str in hex_strings:
            # Try each cmap
            decoded = None
            for cmap in cmaps:
                chars = []
                for i in range(0, len(hex_str), 2):
                    byte_val = int(hex_str[i:i+2], 16)
                    chars.append(cmap.get(byte_val, '?'))
                candidate = ''.join(chars)
                if '?' not in candidate and len(candidate) > 0:
                    decoded = candidate
                    break
            if decoded:
                page_text.append(decoded)
        
        # Also try to extract regular parenthesized strings
        paren_strings = re.findall(r'\(([^)]+)\)\s*Tj', s)
        for ps in paren_strings:
            if all(32 <= ord(c) <= 126 for c in ps):
                page_text.append(ps)
        
        # Extract Td-positioned text blocks
        td_blocks = re.findall(r'([\d.]+)\s+([-\d.]+)\s+Td\s+<([0-9A-Fa-f]+)>\s+Tj', s)
        
        if page_text:
            all_text.append(' '.join(page_text))
    
    return '\n'.join(all_text)

def extract_transactions_simple(pdf_path):
    """
    Alternative: extract raw bytes and look for date/amount patterns
    by examining the actual encoded values we know from the font maps.
    """
    with open(pdf_path, 'rb') as f:
        data = f.read()
    
    streams = re.findall(b'stream\r?\n(.*?)\r?\nendstream', data, re.DOTALL)
    
    all_decoded = []
    cmaps = []
    
    # First pass: collect all cmaps
    for s in streams:
        try:
            d = zlib.decompress(s).decode('utf-8', errors='ignore')
            if 'beginbfchar' in d or 'beginbfrange' in d:
                cmaps.append(parse_cmap(d))
        except:
            pass
    
    # Second pass: decode text streams
    for s in streams:
        try:
            d = zlib.decompress(s).decode('utf-8', errors='ignore')
            if 'BT' not in d:
                continue
            
            # Collect all hex chars in order for this stream
            hex_chars = re.findall(r'<([0-9A-Fa-f]{2})>\s*Tj', d)
            
            line_chars = []
            for hc in hex_chars:
                byte_val = int(hc, 16)
                decoded_char = '?'
                for cmap in cmaps:
                    if byte_val in cmap:
                        decoded_char = cmap[byte_val]
                        break
                line_chars.append(decoded_char)
            
            if line_chars:
                all_decoded.append(''.join(line_chars))
        except:
            pass
    
    return '\n'.join(all_decoded)

if __name__ == '__main__':
    if len(sys.argv) < 2:
        print("Usage: python3 extract_pdf.py <pdf_path>", file=sys.stderr)
        sys.exit(1)
    
    pdf_path = sys.argv[1]
    
    # Try method 1
    text = extract_text_from_pdf(pdf_path)
    if len(text.strip()) > 100:
        print(text)
        sys.exit(0)
    
    # Try method 2
    text = extract_transactions_simple(pdf_path)
    if len(text.strip()) > 100:
        print(text)
        sys.exit(0)
    
    print("", file=sys.stderr)
    sys.exit(1)
