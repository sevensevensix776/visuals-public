# Spec blocks in Markdown

Made-up data for the three blocks that began as spec section kinds.

:::timeline start=10:00 end=15:00 title="Your window"
shade | 10:20-14:05 | away
You | 10:20 | left | you
You | 14:05 | back | you
Jobs | 11:25 | key rotated | live | The old key was **11 months** old.
Jobs | 13:30 | waiting on you | waiting
:::

:::hours
9a | rain | 63° | 97% {hot}
4p | cloudy | 66°
:::

:::decisions filter_by=tags filter_key=area filter_tags="To try"
### Ship the parser
- **Pick:** Yes, deploy now
- **Tags:** parser, To try
- **Why:**
  - 12 of 12 samples parse.
  - Nothing else is queued.
- **Risk:** It fails closed.

### Archive the old reports
**Pick:** Archive, keep 90 days
**Tags:** files
**State:** hold
:::

:::timeline start=15:00 end=10:00
Jobs | 11:25 | <b>backwards</b> | live
:::
