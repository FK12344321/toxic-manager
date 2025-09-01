import psycopg2
import time
import os
import random 
from datetime import datetime, timedelta
from threading import Thread

TIMEOUT = int(os.getenv("TIMEOUT"))
TRANSACTIONS = 5000

tables = ["pretixbase_eventlock",
        "pretixbase_device_limit_events",
        "pretixbase_order",
        "pretixbase_cachedfile",
        "pretixbase_attendeeprofile",
        "pretixbase_customerssogrant",
        "pretixbase_eventfooterlink",
        "pretixbase_customerssoaccesstoken",
        "pretixbase_customerssoclient",
        "pretixbase_discount",
        "pretixbase_event_settingsstore",
        "pretixbase_eventmetavalue",
        "pretixbase_exchangerate",
        "pretixbase_checkinlist_gates",
        "pretixbase_globalsettingsobject_settingsstore",
        "pretixbase_checkinlist_limit_products",
        "pretixbase_discount_benefit_limit_products",
        "pretixbase_discount_condition_limit_products",
        "pretixbase_item_require_membership_types",
        "pretixbase_itemcategory",
        "pretixbase_itemaddon",
        "pretixbase_itemmetaproperty",
        "pretixbase_itemmetavalue",
        "pretixbase_itemvariation_require_membership_types",
        "pretixbase_itembundle",
        "pretixbase_itemvariation",
        "pretixbase_itemvariationmetavalue",
        "pretixbase_cachedcombinedticket",
        "pretixbase_cancellationrequest",
        "pretixbase_invoiceaddress",
        "pretixbase_orderpayment",
        "pretixbase_blockedticketsecret",
        "pretixbase_cachedticket",
        "pretixbase_membership",
        "pretixbase_orderrefund",
        "pretixbase_organizer",
        "pretixbase_customer",
        "pretixbase_device",
        "pretixbase_gate",
        "pretixbase_giftcardacceptance",
        "pretixbase_giftcardtransaction",
        "pretixbase_invoice",
        "pretixbase_giftcard",
        "pretixbase_mediumkeyset",
        "pretixbase_membershiptype",
        "pretixbase_eventmetaproperty",
        "pretixbase_reusablemedium",
        "pretixbase_customerssoprovider",
        "pretixbase_organizer_settingsstore",
        "pretixbase_organizerfooterlink",
        "pretixbase_question_items",
        "pretixbase_question",
        "pretixbase_questionanswer",
        "pretixbase_questionoption",
        "pretixbase_questionanswer_options",
        "pretixbase_quota_items",
        "pretixbase_quota_variations",
        "pretixbase_revokedticketsecret",
        "pretixbase_event",
        "pretixbase_seatingplan",
        "pretixbase_checkinlist",
        "pretixbase_subevent",
        "pretixbase_checkin",
        "pretixbase_invoiceline",
        "pretixbase_quota",
        "pretixbase_seatcategorymapping",
        "pretixbase_seat",
        "pretixbase_subeventitem",
        "pretixbase_subeventitemvariation",
        "pretixbase_subeventmetavalue",
        "pretixbase_taxrule",
        "pretixbase_orderfee",
        "pretixbase_item",
        "pretixbase_team",
        "pretixbase_transaction",
        "pretixbase_team_limit_events",
        "pretixbase_teamapitoken",
        "pretixbase_teaminvite",
        "pretixbase_user",
        "pretixbase_team_members",
        "pretixbase_user_groups",
        "pretixbase_user_user_permissions",
        "pretixbase_logentry",
        "pretixbase_notificationsetting",
        "pretixapi_oauthgrant",
        "pretixapi_oauthaccesstoken",
        "pretixapi_oauthapplication",
        "pretixapi_oauthrefreshtoken",
        "pretixbase_scheduledeventexport",
        "pretixbase_scheduledorganizerexport",
        "pretixbase_staffsession",
        "pretixbase_staffsessionauditlog",
        "pretixbase_u2fdevice",
        "pretixbase_voucher",
        "pretixbase_cartposition",
        "pretixbase_orderposition",
        "pretixbase_waitinglistentry",
        "pretixbase_webauthndevice",
        "pretixbase_userknownloginsource",
        "pretixbase_saleschannel",
        "pretixbase_discount_limit_sales_channels",
        "pretixbase_event_limit_sales_channels",
        "pretixbase_item_limit_sales_channels",
        "pretixbase_itemvariation_limit_sales_channels",
        "pretixbase_checkinlist_auto_checkin_sales_channels",
        "pretixapi_oauthaccesstoken_organizers",
        "pretixapi_oauthgrant_organizers",
        "pretixapi_apicall",
        "pretixapi_oauthidtoken",
        "pretixapi_oauthidtoken_organizers",
        "pretixapi_webhookcallretry",
        "pretixapi_webhook",
        "pretixapi_webhook_limit_events",
        "pretixapi_webhookcall",
        "pretixapi_webhookeventlistener",
        "pretixbase_historicpassword",
        "pretixhelpers_thumbnail",
        "pretixmultidomain_knowndomain" ] 

def run_trans(conn, to): 
    with conn.cursor() as cursor:
        table = random.choice(tables)
        cursor.execute("BEGIN")
        # cursor.execute(f'SET statement_timeout={to*1000}') 
        # cursor.execute(f'select count(*) from {table}')



def create_transactions():
    conn_params = {
        "dbname": "pretix",
        "user": "toxic",
        "password": "toxic",
        "host": "10.90.137.229",
        "port": "5432"
    }
    conn = psycopg2.connect(**conn_params)
    threads = []

    start = datetime.now()
    to = 0
    while to < TIMEOUT:
        try:
            print(f"Creating transaction")
            to = (start + timedelta(seconds=TIMEOUT) - datetime.now()).seconds      
            time.sleep(0.1)
            thread = Thread(target = run_trans, args=(conn,to,))
            thread.start()
            threads.append(thread)
        except Exception as e:
            # print(f"Error creating transaction: {str(e)}")
            pass
    
    print('here')
    for thread in threads:
        thread.join() 
    
    conn.close()

create_transactions()