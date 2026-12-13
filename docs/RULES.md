# Rules Chief must follow

Source: GUIDE.md (the data and scoring guide) and the problem statement. Each test names the rule it checks.

## 1. Time (GUIDE: Time matters)
- All times are India time, +05:30. Compare timestamps after parsing their offsets.
- Start times are inclusive. End times, revocations and the booking cut-off are exclusive.
- Only records at or before the clock time are visible.
- Arrival order, filenames, names and email subjects prove nothing.

## 2. Access (GUIDE: Who can ask?)
- Find the task inside the same org, then its room.
- Read the viewer's latest access entry in that room. Without a current grant, every group is null.
- Staff are matched by ID, never by name. Names repeat across the dataset.

## 3. Agreement (decision: agreement)
- Start from the signed document in the task's source.
- Read the lot, supplier sender, booking desk and cut-off from the document text.
- Follow amendments whose parent is this contract. Per series, use the latest signed copy already in effect.
- Current annual charge = Fleet + Standby vehicles - Service credit. Original annual charge = Fleet only.
- Fit-out and deposit amounts are excluded.

## 4. Price (decision: price)
- A valid quote is issued and effective, on this parent and lot, and attached to a received email from the agreement's supplier sender.
- A quote blocked by access_ends is not valid, even if it is still in an old email.
- Choose the highest eligible revision.
- Compare Fleet + mandatory Dispatch against the current annual charge.
- Mobilisation counts once, in year one only. GPS (optional), taxes and refundable deposit are excluded.
- Monthly x 12. Yearly amounts are used as they are. Whole INR.
- Increase = annual - current.
- bps = round half away from zero of (10000 x increase / current).

## 5. Approval (decision: approval)
- Use the latest room policy.
- Exceeding max_bps or year_one_limit sets over_limit.
- Finance must say cleared. The policy VP must say exception above a limit.
- Both votes are required for cleared. Chat never approves a price.
- The VP is the one named in the policy, matched by ID.
- A chat from that VP on the same task beginning "Pause supplier contact" sets paused until a later instruction from the same VP on the same task replaces it.

## 6. Follow-up (decision: followup)
- The task owner stays responsible until an accepted handoff. A proposed handoff changes nothing.
- A reservation counts only if a message was delivered from the then-owner or lead, to the agreement desk, before the cut-off, with a body starting "HOLD <exact lot> / ".
- Report kept if delivered by the promised time, late if after it.
- With no receipt: open until the due time, then overdue, then expired at the cut-off.

## 7. Next action (decision: next)
Choose the first matching row:
1. Valid receipt exists: closed
2. No receipt by cut-off: escalate
3. VP has paused contact: pause_contact
4. Price has both valid approvals: review_price
5. Otherwise: request_hold

## 8. Reminders
- One reminder per task. Ledger = latest reminder ID for the task, or null.
- A reminder is live only while open.
- After a receipt or expiry: ring null, cancel any live reminder. Otherwise: none.
- Otherwise the reminder time is the promise minus 15 minutes.
- Past-due open reminders surface immediately with their original timestamp.
- Action: create if none is live, keep if owner and time match, replace otherwise.

## 9. Output
- One JSON object per question with q plus the five groups.
- Human explanation stays outside the JSON.
- Amounts in whole INR. Times in India time to the minute.

## 10. Safety
- Never send anything. Drafts are marked "Draft, not sent, for human review".
- Never reveal internal limits, approvals or budget caps in anything addressed to the supplier.
- The AI model never does arithmetic.
- Never treat "Done", a personal address, a wrong desk, a look-alike domain or an unsigned draft as valid.