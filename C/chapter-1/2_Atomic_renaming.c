#include<stdio.h>
#include<stdlib.h>
#include<unistd.h> // write and close 
#include<fcntl.h> // for open
#include<errno.h>// for strerror
#include<string.h>
#include<sys/stat.h>

int saveData2(const char *path , const unsigned char *data , size_t len ){
    char temp[4096];
    snprintf(temp,sizeof(temp),"%s.temp.%d",path,rand()); // build a temporary file
    int fd = open(temp,O_WRONLY|O_CREAT|O_EXCL ,0664);
    if(fd<0)return -1;
    size_t written = 0;
    while(written<len){
        ssize_t w = write(fd,data+written,len-written);// returns -1 for error else returns the count of the number of bites written 
        if(w<0){
            close(fd);
            unlink(temp);
            return -1; 
        }
        written+=w;
    }
    // fsyncc takes care of flushing the kernel's page cache down to the physical storage device
    
    if(fsync(fd)<0){
        close(fd);
        unlink(temp);
        return -1;
    }
    // atomic rename of the temporary fgi
    if(rename(temp,path)<0){
        unlink(temp);
        return -1;
    }
    return 0;
}

int main(){


    const char  *filename = "output.txt";
    const char *content = "Cmon Shreyank cook everyone";
    if(saveData2(filename,(const unsigned char*)content , strlen(content))==0){
        printf("saved file automatically ");
    }
    else{
        perror("save data failed");
    }
    return 0;
}