# migadu_mailbox resources can be imported by specifying the local part
# and the domain name of the mailbox to import. Spell the local part
# exactly as the configuration does: the provider keeps the spelling it
# is given, and a different one plans a replacement of the mailbox.
terraform import migadu_mailbox.mailbox 'local_part@domain_name'
