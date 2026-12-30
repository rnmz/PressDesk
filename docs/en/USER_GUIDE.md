# PressDesk — user guide

## Getting started

1. Start the application using the [README](../../README.md). On first sign-in, create an administrator using the setup token configured at launch.
2. Add a publication and set its page format, currency and time zone.
3. In Issues, save a schedule, preview dates and generate the issues.
4. In Blocks and tariffs, add an advertising block and set a price.
5. Add a customer, create an order and select issues for each advertisement.
6. Move the order to awaiting confirmation, then record a simulated payment.

Open Help from the menu or the question mark in the header. The sign-in screen also links to the guide. Search help by topic text. The interface defaults to English; choose Russian in the language selector at any time. The choice is saved in the browser.

## Working with records

### Publications and issues

Each publication has its own settings, schedule and tariffs. Open a publication to edit or archive it. Issues provides calendar, list and deadline views. Open an issue to see its history and available transitions. Choose a free date for a manual issue. Generating issues never books advertisements automatically. Open ad intake for each issue. Save, submit and confirm orders before the earliest selected cutoff. If intake closes, remove or replace that issue in the draft. For an already submitted order, resolve any receipts before cancelling and rebooking. Cancel active bookings before moving or cancelling an issue. Set page count before saving the first layout.

### Blocks and tariffs

Select a publication and add a block with a unique code and dimensions in millimetres. Assign a tariff with an effective date and reason. Change the viewing date to see the applicable price. Existing bookings retain their saved prices.

### Customers and orders

Search before adding a customer. Review possible duplicates and use Save separately when appropriate. Open a customer to edit or archive the record.

Choose a customer and publication, then select a block format and the issues for the advertisement. Search issues by date or number. Selections are kept when changing months. Enter the advertisement content before adding it to the order. Free advertisements require a reason. Add further advertisements as needed. Drafts can be edited and accept JPG, PNG, WebP or PDF attachments up to 20 MiB. PNG and JPEG files must also fit within 24 million pixels. Open the order card for status actions and history.

The navigation groups advertising work, production and administration. In a role card, permissions are grouped by area. The block catalogue date changes the price preview. Open a block to assign a new tariff. Payment operations show which amounts are available and disable unavailable operations.

Order actions show a confirmation explaining the next step. Sending a draft for
confirmation locks draft editing. Placement actions record preparation, layout
and proofing manually. Confirm publication only after the issue has actually
been published. Cancelling requires a reason and is unavailable while net
payments remain or the order contains published placements.

The order card separates commercial actions, payment balances and advertisements.
Expand an advertisement to see its materials and placements by issue. Each
placement shows its price, status and next action. Order actions affect the
whole order. Cancelling a placement affects only that issue.

The placement buttons record work already performed. “Mark materials ready” means
the materials are ready, “Mark as laid out” means the advertisement was placed
on the page, and “Mark as checked” means it was checked. Confirm publication
after the issue actually appeared. An archived published issue still permits
this confirmation. Order totals exclude cancelled placements.

The payment section shows received and outstanding amounts for users with
payment access. Cancelling an order or any of its placements requires returning
all net receipts for the order. Release allocations before recording a refund.
The card disables cancellation while a known balance contains received funds.
Users without payment access can ask a payment operator to check the balance.

### Simulated payments

Move the order out of draft before recording a payment. Open Payments from the order or create a simulated payment in the ledger. Search by order number or customer. The outstanding balance fills the amount field and can be reduced for a partial payment. Select the currency and method. Allocate funds to the order; choosing an advertisement or appearance is optional under **Choose specific target**. Release allocations before refunding. A reversal returns a full payment with no prior refunds. Return all received funds before cancelling an order.

Payments are simulated and persisted in the database. Bank connections, real charges and separate financial adjustments are unavailable.

Each payment belongs to one order. Available funds can be allocated within
that order or refunded. The outstanding order balance includes unallocated
receipts, so it can be zero while funds are still available for allocation.

### Access and troubleshooting

Administrators assign permissions to roles and roles to employees. If an action is missing, check permissions and publication activity. Refresh a card after a conflict. Check the month, status and schedule if issues are missing. Check the server after a connection error and review the ledger before retrying a payment.

### Layout and PDF

Open an issue in the calendar and select **Open layout and PDF**. Confirm an order to reserve space. Mark materials ready before using its attachments. Select a page,
add text, a rectangle, a line or an advertisement. Drag objects on the page or
enter their coordinates in millimetres. Select an image attachment for an ad
when needed. PDF attachments cannot be embedded directly.

Save a version to check for empty pages, overlaps, missing advertisements and
incorrect ad sizes. Use **Back to issues** to reopen the issue card. Advance
the issue through layout and proofing. In each order, mark its placements
prepared, placed and checked after completing those steps. Approve the issue
for print in its card. Return to the layout and select **Create PDF**. The download
appears under PDF exports when rendering succeeds. Editing an approved or exported version before publication returns the issue to proofing. Earlier exports remain available. Moving a checked frame requires another check. Deleting a frame returns its placement to prepared. Exporting does not confirm publication.

PDF generation requires a local Chromium executable. Configure
PRESSDESK_CHROMIUM_PATH if automatic detection fails. Output is RGB and
requires independent prepress validation for PDF/X or CMYK workflows.

![Layout editor and object properties](images/layout.png)

### Import a PDF page

In **Layout and PDF**, select the destination page, choose **Import PDF** and
pick a source page. Review the preview before replacing the page. Replacement
removes its existing objects and ad links. Use Undo to restore them before saving.
Check line breaks and font sizes. Select a text or image object to link it to
an available booking. This uses the booked dimensions. For a scan or complex
artwork, import the page as a single image. The importer does not perform OCR.

### Reservations and recovery

Open **Reserve space**, select a confirmed ad and choose a page with enough room. Adjust the frame and save a version to share it. Amber frames await materials and block final export. Remove the frame and save to release the space without cancelling the order.

To move an existing booking, select the ad in **Reserve space**, choose another available page and save. This preserves the frame contents. Recheck previously proofed placements after a move.

Cancelling a placement or order releases its frames in a new layout version. Reload any older open copy. Restoring an older version skips cancelled placements.

The editor saves a private server draft after a pause. Wait for the saved indicator. On reopening, recover or discard that draft. Select **Save version** to share your edits. In **Version history**, choose by author and date, load a version and review its placements. Saving creates a new version.

If saving reports a conflict, keep the current tab open. Check the latest shared version in a second tab before deciding which changes to keep. Reapply any missing edits to the latest version. There is no automatic merge. A saved version cannot contain an ad that overlaps another object or differs from its booked size.

### Dashboard and notifications

Choose a publication and month to see active issues, sales and unread notifications. Notifications include stage deadlines within 48 hours, overdue work, missing materials and outstanding order balances. Read markers are local to the current account and browser. Each balance covers the entire order. Avoid adding balances across months.

### Issue profitability

If booked sales are 5,250.50 and costs are 100.25 in the same currency, the result is 5,150.25. A customer payment reduces the outstanding order balance without adding revenue a second time. Viewing costs requires access to production, orders and payments. Editing them requires payment management rights as well.

On the dashboard or in reports, select **Issue costs** to record or replace the total expenses for an issue. Enter zero explicitly if there are no costs. The result is booked ad sales less these costs. Payments are tracked separately. The total stays blank until all included issues have costs. Both CSV and Excel exports respect report filters.

### Monthly reports

Choose a publication and month in **Reports**. The scheduled date determines
which issues appear. Select a timing category to filter the results. Users with
sales access can review paid and free placements and sales by employee.
Choose **Download CSV** or **Download Excel** (.xlsx). Both use the interface language for column headings. Excel opens with an issues sheet. Depending on your permissions, separate sheets show ad sales, sales by salesperson and format, and issue profitability. Mixed-currency totals and amounts over 15 digits are saved as text to preserve their values.

![Monthly production and sales](images/reports.png)

### A lost response

Retry creation from the same open form without changing its fields. If the form has been closed or the order has changed, search for the customer in Orders before creating another draft. Check the payment ledger separately.
