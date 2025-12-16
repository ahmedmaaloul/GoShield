#!/bin/bash

echo "Starting Demo: GoShield Rate Limiter"
echo "Sending 15 requests. First 10 should be ALLOWED. Next 5 should be BLOCKED."
echo "---------------------------------------------------------"

for i in {1..15}
do
   echo -n "Request #$i: "
   # Send request, silent curl, print status code and body
   status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080)
   
   if [ "$status" -eq 200 ]; then
       echo -e "\033[32mALLOWED (200 OK)\033[0m"
   elif [ "$status" -eq 429 ]; then
       echo -e "\033[31mBLOCKED (429 Too Many Requests)\033[0m"
   else
       echo "Unexpected Status: $status"
   fi
   
   # Small delay to make demo readable
   sleep 0.2
done

echo "---------------------------------------------------------"
echo "Demo Complete."
